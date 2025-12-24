package commands

import (
	"fmt"
	"strings"
	"time"

	"github.com/JoSoft/zkvote/internal/service"
	"github.com/spf13/cobra"
)

// NewElectionCmd creates the election command
func NewElectionCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "election",
		Short: "Manage elections",
		Long:  `Create, list, and view elections.`,
	}

	cmd.AddCommand(newElectionCreateCmd(dataDir, dbDriver, dbDSN))
	cmd.AddCommand(newElectionListCmd(dataDir, dbDriver, dbDSN))
	cmd.AddCommand(newElectionShowCmd(dataDir, dbDriver, dbDSN))

	return cmd
}

func newElectionCreateCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var (
		title       string
		description string
		candidates  string
		duration    int
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new election",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse candidates
			candidateList := strings.Split(candidates, ",")
			for i := range candidateList {
				candidateList[i] = strings.TrimSpace(candidateList[i])
			}

			// Initialize storage
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			electionService := service.NewElectionService(store)

			// Create election
			startTime := time.Now()
			endTime := startTime.Add(time.Duration(duration) * time.Hour)

			election, authorityKeys, err := electionService.CreateElection(
				title,
				description,
				candidateList,
				startTime,
				endTime,
			)
			if err != nil {
				return fmt.Errorf("failed to create election: %w", err)
			}

			fmt.Printf("✓ Election created successfully!\n\n")
			fmt.Printf("Election ID: %s\n", election.ID)
			fmt.Printf("Title: %s\n", election.Title)
			fmt.Printf("Candidates: %s\n", strings.Join(election.Candidates, ", "))
			fmt.Printf("Start: %s\n", election.StartTime.Format(time.RFC3339))
			fmt.Printf("End: %s\n", election.EndTime.Format(time.RFC3339))
			fmt.Printf("Status: %s\n\n", election.Status)

			// Save authority keys
			keyFile := fmt.Sprintf("%s/authority_%s.key", *dataDir, election.ID)
			if err := saveAuthorityKeys(authorityKeys, keyFile); err != nil {
				fmt.Printf("Warning: Failed to save authority keys: %v\n", err)
			} else {
				fmt.Printf("Authority keys saved to: %s\n", keyFile)
				fmt.Printf("⚠️  Keep this file secure! It's needed to compute the tally.\n")
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&title, "title", "t", "", "Election title (required)")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Election description")
	cmd.Flags().StringVarP(&candidates, "candidates", "c", "", "Comma-separated list of candidates (required)")
	cmd.Flags().IntVar(&duration, "duration", 24, "Election duration in hours")

	cmd.MarkFlagRequired("title")
	cmd.MarkFlagRequired("candidates")

	return cmd
}

func newElectionListCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all elections",
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			electionService := service.NewElectionService(store)
			elections, err := electionService.ListElections()
			if err != nil {
				return fmt.Errorf("failed to list elections: %w", err)
			}

			if len(elections) == 0 {
				fmt.Println("No elections found.")
				return nil
			}

			fmt.Printf("Found %d election(s):\n\n", len(elections))
			for _, election := range elections {
				fmt.Printf("ID: %s\n", election.ID)
				fmt.Printf("  Title: %s\n", election.Title)
				fmt.Printf("  Status: %s\n", election.Status)
				fmt.Printf("  Candidates: %s\n", strings.Join(election.Candidates, ", "))
				fmt.Printf("  End: %s\n\n", election.EndTime.Format(time.RFC3339))
			}

			return nil
		},
	}
}

func newElectionShowCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	return &cobra.Command{
		Use:   "show [election-id]",
		Short: "Show election details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			electionID := args[0]

			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			electionService := service.NewElectionService(store)
			election, err := electionService.GetElection(electionID)
			if err != nil {
				return fmt.Errorf("failed to get election: %w", err)
			}

			fmt.Printf("Election Details:\n\n")
			fmt.Printf("ID: %s\n", election.ID)
			fmt.Printf("Title: %s\n", election.Title)
			fmt.Printf("Description: %s\n", election.Description)
			fmt.Printf("Status: %s\n", election.Status)
			fmt.Printf("Created: %s\n", election.CreatedAt.Format(time.RFC3339))
			fmt.Printf("Start: %s\n", election.StartTime.Format(time.RFC3339))
			fmt.Printf("End: %s\n\n", election.EndTime.Format(time.RFC3339))

			fmt.Printf("Candidates:\n")
			for i, candidate := range election.Candidates {
				fmt.Printf("  [%d] %s\n", i, candidate)
			}

			if election.Results != nil {
				fmt.Printf("\nResults:\n")
				for i, count := range election.Results {
					fmt.Printf("  %s: %d votes\n", election.Candidates[i], count)
				}
			}

			return nil
		},
	}
}
