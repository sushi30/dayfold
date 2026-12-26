package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

const FeedItems = "feed_items"

func init() {
	migrations.Register(createFeedItems, removeFeedItems)
}

func createFeedItems(app core.App) error {
	// Leave the native record API rules locked to PocketBase superusers.
	feed := core.NewBaseCollection(FeedItems)
	firstRank := 1.0
	feed.Fields.Add(
		&core.SelectField{Name: "kind", Required: true, MaxSelect: 1, Values: []string{"article", "weather", "event", "market"}},
		&core.TextField{Name: "title", Required: true, Max: 250},
		&core.TextField{Name: "summary", Max: 2000},
		&core.DateField{Name: "added_at", Required: true},
		&core.NumberField{Name: "rank", OnlyInt: true, Min: &firstRank},
		&core.JSONField{Name: "details", MaxSize: 16384},
	)
	feed.AddIndex("idx_feed_items_added_at", false, "added_at", "")
	return app.Save(feed)
}

func removeFeedItems(app core.App) error {
	feed, err := app.FindCollectionByNameOrId(FeedItems)
	if err != nil {
		return err
	}
	return app.Delete(feed)
}
