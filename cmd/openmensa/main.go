// Command openmensa is a small command-line interface for the OpenMensa
// API. It is useful for quick lookups from a terminal and doubles as a
// smoke test for the go-openmensa library.
//
// Usage:
//
//	openmensa canteens [pattern]         list canteens, or those matching pattern
//	openmensa days <canteen-id>          list a canteen's upcoming opening days
//	openmensa menu <canteen-id> [date]   show a canteen's menu (default: today)
//	openmensa version                    print the library version
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	openmensa "github.com/j0hax/go-openmensa/v2"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "openmensa:", err)
		os.Exit(1)
	}
}

// run dispatches a single CLI invocation. It is separated from main so it
// can be tested against an in-memory writer.
func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		usage(stdout)
		return nil
	}

	client := openmensa.NewClient()
	ctx := context.Background()

	switch args[0] {
	case "canteens":
		return runCanteens(ctx, client, stdout, args[1:])
	case "days":
		return runDays(ctx, client, stdout, args[1:])
	case "menu":
		return runMenu(ctx, client, stdout, args[1:])
	case "version":
		fmt.Fprintf(stdout, "openmensa %s\n", openmensa.ResolvedVersion())
		return nil
	case "help", "-h", "--help":
		usage(stdout)
		return nil
	default:
		fmt.Fprintf(stdout, "openmensa: unknown command %q\n\n", args[0])
		usage(stdout)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runCanteens(ctx context.Context, client *openmensa.Client, stdout io.Writer, args []string) error {
	fs := flag.NewFlagSet("canteens", flag.ContinueOnError)
	fs.SetOutput(stdout)
	if err := fs.Parse(args); err != nil {
		return err
	}

	var (
		canteens []openmensa.Canteen
		err      error
	)
	if fs.NArg() > 0 {
		canteens, err = client.Canteens.Search(ctx, fs.Arg(0))
	} else {
		canteens, err = client.Canteens.All(ctx)
	}
	if err != nil {
		return err
	}

	for _, c := range canteens {
		fmt.Fprintf(stdout, "%d\t%s\t%s\n", c.ID, c.Name, c.City)
	}
	return nil
}

func runDays(ctx context.Context, client *openmensa.Client, stdout io.Writer, args []string) error {
	fs := flag.NewFlagSet("days", flag.ContinueOnError)
	fs.SetOutput(stdout)
	if err := fs.Parse(args); err != nil {
		return err
	}

	canteenID, err := canteenArg(fs)
	if err != nil {
		return err
	}

	days, err := client.Days.List(ctx, canteenID)
	if err != nil {
		return err
	}
	for _, day := range days {
		fmt.Fprintln(stdout, day)
	}
	return nil
}

func runMenu(ctx context.Context, client *openmensa.Client, stdout io.Writer, args []string) error {
	fs := flag.NewFlagSet("menu", flag.ContinueOnError)
	fs.SetOutput(stdout)
	if err := fs.Parse(args); err != nil {
		return err
	}

	canteenID, err := canteenArg(fs)
	if err != nil {
		return err
	}

	date := time.Now()
	if fs.NArg() > 1 {
		if date, err = time.Parse(openmensa.DateLayout, fs.Arg(1)); err != nil {
			return fmt.Errorf("invalid date %q (want YYYY-MM-DD): %w", fs.Arg(1), err)
		}
	}

	// Fetch the canteen so the output can carry a friendly header.
	canteen, err := client.Canteens.Get(ctx, canteenID)
	if err != nil {
		return err
	}

	meals, err := client.Meals.List(ctx, canteenID, date)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "%s (%s) — %s\n", canteen.Name, canteen.City, date.Format(openmensa.DateLayout))
	if len(meals) == 0 {
		fmt.Fprintln(stdout, "No meals listed.")
		return nil
	}

	for _, meal := range meals {
		fmt.Fprintf(stdout, "- %s", meal.Name)
		if meal.Category != "" {
			fmt.Fprintf(stdout, " [%s]", meal.Category)
		}
		fmt.Fprintln(stdout)
		for _, group := range slices.Sorted(maps.Keys(meal.Prices)) {
			fmt.Fprintf(stdout, "    %s: %.2f €\n", group, meal.Prices[group])
		}
	}
	return nil
}

// canteenArg reads and validates the required numeric canteen ID.
func canteenArg(fs *flag.FlagSet) (int, error) {
	if fs.NArg() < 1 {
		return 0, fmt.Errorf("missing canteen ID")
	}
	id, err := strconv.Atoi(fs.Arg(0))
	if err != nil {
		return 0, fmt.Errorf("invalid canteen ID %q: %w", fs.Arg(0), err)
	}
	return id, nil
}

func usage(stdout io.Writer) {
	fmt.Fprint(stdout, `openmensa — query the OpenMensa API

Usage:
  openmensa canteens [pattern]         list canteens, or those matching pattern
  openmensa days <canteen-id>          list a canteen's upcoming opening days
  openmensa menu <canteen-id> [date]   show a canteen's menu (default: today)
  openmensa version                    print the library version

Arguments:
  canteen-id   numeric OpenMensa canteen ID (e.g. 7 for Contine, Hannover)
  date         menu date in YYYY-MM-DD format
`)
}
