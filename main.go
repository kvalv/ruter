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
		input := args[0]
		dest := args[1]

		// Find destination stop by name (case insensitive)
		stop, err := ruter.FindStopPlaceByName(input)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: destination '%s' not found\n", input)
			os.Exit(1)
		}

		slog.Info("Stop place found", slog.String("Name", stop.Name), slog.String("ID", stop.ID))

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
			stop, err := ruter.FindStopPlaceByName(dest)
			if err != nil {
				slog.Error("Not supported destination")
			}
			for _, dep := range departures {
				if dep.Destination.Name == stop.Name {
					match = &dep
					break
				}
				slog.Info("No match",
					slog.String("dest", dep.Destination.Name),
					slog.String("id", dep.Destination.ID),
					slog.String("searchID", stop.ID),
				)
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
