package feedmcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sushi30/dayfold/backend/internal/pbmodels"
	"github.com/sushi30/dayfold/backend/pb_migrations"
)

type listInput struct {
	Day      string `json:"day,omitempty" jsonschema:"Local calendar date in YYYY-MM-DD format. Defaults to today"`
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA time zone. Defaults to Europe/Berlin"`
	Sort     string `json:"sort,omitempty" jsonschema:"recommended, newest, or oldest. Defaults to recommended"`
	Limit    int    `json:"limit,omitempty" jsonschema:"Maximum number of cards, from 1 to 50. Defaults to 20"`
}

type getInput struct {
	ID string `json:"id" jsonschema:"PocketBase feed item ID"`
}

type card struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Summary string `json:"summary,omitempty"`
	AddedAt string `json:"added_at"`
	Rank    int    `json:"rank,omitempty"`
	Details any    `json:"details,omitempty"`
}

type listOutput struct {
	Day   string `json:"day"`
	Items []card `json:"items"`
}

func Run(ctx context.Context, app core.App) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "dayfold", Version: "0.1.0"}, nil)
	mcp.AddTool(server, readTool("list_feed_items", "List cards added on a calendar day."), func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, listOutput, error) {
		output, err := listCards(ctx, app, input)
		return nil, output, err
	})
	mcp.AddTool(server, readTool("get_feed_item", "Get one feed card by ID."), func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, card, error) {
		output, err := getCard(ctx, app, input.ID)
		return nil, output, err
	})
	return server.Run(ctx, &mcp.StdioTransport{})
}

func readTool(name, description string) *mcp.Tool {
	return &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}
}

func listCards(ctx context.Context, app core.App, input listInput) (listOutput, error) {
	start, err := dayStart(input)
	if err != nil {
		return listOutput{}, err
	}

	limit := input.Limit
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 50 {
		return listOutput{}, errors.New("limit must be between 1 and 50")
	}

	orders := map[string][]string{
		"recommended": {"(CASE WHEN rank = 0 THEN 1 ELSE 0 END)", "rank ASC", "added_at DESC", "id ASC"},
		"newest":      {"added_at DESC", "id ASC"},
		"oldest":      {"added_at ASC", "id ASC"},
	}
	sort := input.Sort
	if sort == "" {
		sort = "recommended"
	}
	order, ok := orders[sort]
	if !ok {
		return listOutput{}, errors.New("sort must be recommended, newest, or oldest")
	}
	end := start.AddDate(0, 0, 1)
	rangeFilter := dbx.NewExp("added_at >= {:start} AND added_at < {:end}", dbx.Params{
		"start": start.UTC().Format(types.DefaultDateLayout),
		"end":   end.UTC().Format(types.DefaultDateLayout),
	})
	var records []*pbmodels.FeedItem
	err = app.RecordQuery(migrations.FeedItems).WithContext(ctx).
		Where(rangeFilter).OrderBy(order...).Limit(int64(limit)).All(&records)
	if err != nil {
		return listOutput{}, fmt.Errorf("list feed items: %w", err)
	}

	output := listOutput{Day: start.Format(time.DateOnly), Items: make([]card, 0, len(records))}
	for _, record := range records {
		item, err := toCard(record)
		if err != nil {
			return listOutput{}, err
		}
		output.Items = append(output.Items, item)
	}
	return output, nil
}

func dayStart(input listInput) (time.Time, error) {
	zone := input.Timezone
	if zone == "" {
		zone = "Europe/Berlin"
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return time.Time{}, errors.New("timezone must be a valid IANA time zone")
	}
	day := input.Day
	if day == "" {
		day = time.Now().In(location).Format(time.DateOnly)
	}
	start, err := time.ParseInLocation(time.DateOnly, day, location)
	if err != nil {
		return time.Time{}, errors.New("day must use YYYY-MM-DD format")
	}
	return start, nil
}

func getCard(ctx context.Context, app core.App, id string) (card, error) {
	if id == "" {
		return card{}, errors.New("id is required")
	}
	var record pbmodels.FeedItem
	err := app.RecordQuery(migrations.FeedItems).WithContext(ctx).
		Where(dbx.HashExp{"id": id}).One(&record)
	if errors.Is(err, sql.ErrNoRows) {
		return card{}, errors.New("feed item not found")
	}
	if err != nil {
		return card{}, fmt.Errorf("get feed item: %w", err)
	}
	return toCard(&record)
}

func toCard(record *pbmodels.FeedItem) (card, error) {
	var details any
	raw := record.Details()
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &details); err != nil {
			return card{}, fmt.Errorf("decode details for %s: %w", record.Id, err)
		}
	}
	return card{
		ID: record.Id, Kind: record.Kind(), Title: record.Title(), Summary: record.Summary(),
		AddedAt: record.AddedAt().UTC().Format(time.RFC3339Nano), Rank: record.Rank(), Details: details,
	}, nil
}
