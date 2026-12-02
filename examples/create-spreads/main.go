// Create spread markets on the next basketball or football game as your app:
// a dry run first, then the create, then the same request again to show that
// a repeat is safe.
//
// It needs an OAuth app that STX has granted markets.write, run from an
// address on the app's IP allow-list:
//
//	STX_HOST=demo.stxapp.io STX_OAUTH_CLIENT_ID=... STX_OAUTH_CLIENT_SECRET=... \
//	  go run ./examples/create-spreads -dry-run
//
// Each line is the home team's spread and ends in .5 (-6.5, not -6). Markets
// can be created only before the game starts.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	stx "github.com/stxapp/stx-go"
	"github.com/stxapp/stx-go/oauth"
)

func main() {
	dryRun := flag.Bool("dry-run", false, "check the markets and create nothing")
	flag.Parse()
	ctx := context.Background()
	app, err := oauth.New(oauth.ConfigFromEnv())
	if err != nil {
		log.Fatal(err)
	}
	client, err := app.AppClient([]string{oauth.ScopeEvents, oauth.ScopeMarketsWrite})
	if err != nil {
		log.Fatal(err)
	}

	// Discovery first: say so plainly where this exchange cannot create spreads.
	types, err := client.Markets.Types(ctx)
	if err != nil {
		log.Fatal(err)
	}
	spread := types[stx.RuleSpread]
	if !spread.CanCreateOn("basketball_game") && !spread.CanCreateOn("football_game") {
		log.Fatal("this exchange does not create spread markets")
	}

	// The first game starting in more than an hour that takes spreads.
	soon := time.Now().Add(time.Hour)
	q := &stx.EventsQuery{Status: "scheduled", SortBy: "start_time", SortDirection: "asc"}
	var game *stx.Event
	for e, err := range client.Events.All(ctx, q) {
		if err != nil {
			log.Fatal(err)
		}
		if e.StartTimeISO.After(soon) && spread.CanCreateOn(e.EventType) {
			game = &e
			break
		}
	}
	if game == nil {
		fmt.Println("No upcoming basketball or football game.")
		return
	}
	fmt.Printf("%s (%s) %s\n", game.Title, game.Competition, game.EventID)

	// Lines are the home team's spread: -6.5 means the home team wins by 7 or
	// more. Some competitions take the full game only; the windows then come
	// back rejected with unsupported_rule.
	markets := []stx.NewMarket{
		{Rule: stx.RuleSpread, Line: -6.5},
		{Rule: stx.RuleSpread, Line: 4.5},
		{Rule: stx.RuleSpreadFirstHalf, Line: -3.5},
		{Rule: stx.RuleSpreadQuarter1, Line: -1.5},
	}

	show := func(title string, opts *stx.CreateMarketsOptions) {
		results, err := client.Markets.Create(ctx, game.EventID, markets, opts)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(title)
		for _, r := range results {
			fmt.Printf("  %-8s %-11s %+.1f %s%s\n", r.Status, r.Market.Rule, r.Market.Line, r.MarketID, r.Reason)
		}
	}
	show("Dry run (nothing is created):", &stx.CreateMarketsOptions{DryRun: true, Validate: true})
	if *dryRun {
		return
	}
	show("Creating:", nil)
	show("Sending again (each comes back exists):", nil)
}
