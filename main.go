package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/kvalv/ruter/ruter"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ruter-departure",
	Short: "A CLI tool for getting departure information from Ruter",
	Long:  "A command line interface for retrieving departure times and information from Ruter public transport in Oslo.",
}

var nextCmd = &cobra.Command{
	Use:   "next [destination] [direction]",
	Short: "Get the next departure to a destination in a specific direction",
	Long:  "Get the next departure from any known stop to a destination in the specified direction (west/east).",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		src := args[0]
		dest := args[1]

		// Find destination stop by name (case insensitive)
		stop, err := ruter.FindStop(src)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: destination '%s' not found\n", src)
			os.Exit(1)
		}

		slog.Info("Source stop place found", slog.String("Name", stop.Name), slog.String("ID", stop.ID))

		target, err := ruter.FindStop(dest)
		if err != nil {
			slog.Info("Destination stop not found as stop place, will try directional search", slog.String("dest", dest))
			os.Exit(1)
		}

		departures, err := ruter.DeparturesFrom(*stop)

		var match *ruter.Departure
		switch dest {
		case "west":
			match = departures.NextWest()
		case "east":
			match = departures.NextEast()
		case "north":
			match = departures.NextNorth()
		case "south":
			match = departures.NextSouth()
		default:
			slog.Info("Destination stop is a known stop place", slog.String("Name", target.Name), slog.String("ID", target.ID))
			for _, dep := range departures {
				if dep.Destination.Name == target.Name {
					match = &dep
					break
				}
				slog.Info("No match",
					slog.String("dest", dep.Destination.Name),
					slog.String("id", dep.Destination.ID),
					slog.String("targetID", target.ID),
				)
			}
			// not destination - then try by next targets
			for _, dep := range departures {
				slog.Info("Checking departure",
					slog.String("dest", dep.Destination.Name),
					slog.String("id", dep.Destination.ID),
					slog.Int64("nextStopsCount", int64(len(dep.NextStops))),
				)
				for _, st := range dep.NextStops {
					fmt.Printf("   name=%s (%s) \n", st.Name, st.ID)
					if st.ID == target.ID || st.Name == target.Name {
						match = &dep
						break
					}
				}
			}
		}

		if match == nil {
			slog.Error("No departure found")
			os.Exit(1)
		}
		slog.Info("Departure found", slog.String("Destination", match.Destination.Name), slog.Time("ExpectedDeparture", match.ExpectedDeparture))

		fmt.Println(match.ExpectedDeparture.Format("15:04"))
	},
}

func init() {
	rootCmd.AddCommand(nextCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
