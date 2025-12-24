package commands

import (
	"fmt"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/service"
	"github.com/spf13/cobra"
)

// NewTallyCmd creates the tally command
func NewTallyCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tally",
		Short: "Compute and verify tallies",
		Long:  `Compute final tallies and verify election integrity.`,
	}

	cmd.AddCommand(newTallyComputeCmd(dataDir, dbDriver, dbDSN))
	cmd.AddCommand(newTallyVerifyCmd(dataDir, dbDriver, dbDSN))

	return cmd
}

func newTallyComputeCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var authorityKeyFile string

	cmd := &cobra.Command{
		Use:   "compute [election-id]",
		Short: "Compute the final tally",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			electionID := args[0]

			// Load authority keys
			authorityKeys, err := crypto.LoadAuthorityKeysFromFile(authorityKeyFile)
			if err != nil {
				return fmt.Errorf("failed to load authority keys: %w", err)
			}

			// Initialize services
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			tallyService := service.NewTallyService(store)
			electionService := service.NewElectionService(store)

			// Compute tally
			tally, err := tallyService.ComputeTally(electionID, authorityKeys)
			if err != nil {
				return fmt.Errorf("failed to compute tally: %w", err)
			}

			// Get election for candidate names
			election, err := electionService.GetElection(electionID)
			if err != nil {
				return fmt.Errorf("failed to get election: %w", err)
			}

			fmt.Printf("✓ Tally computed successfully!\n\n")
			fmt.Printf("Election: %s\n", election.Title)
			fmt.Printf("Total Votes: %d\n\n", tally.TotalVotes)

			fmt.Printf("Results:\n")
			for i, count := range tally.Results {
				percentage := float64(count) / float64(tally.TotalVotes) * 100
				fmt.Printf("  %s: %d votes (%.1f%%)\n", election.Candidates[i], count, percentage)
			}

			fmt.Printf("\n🎉 Election tallied at: %s\n", tally.ComputedAt.Format("2006-01-02 15:04:05"))

			return nil
		},
	}

	cmd.Flags().StringVarP(&authorityKeyFile, "authority-key", "a", "", "Authority key file (required)")
	cmd.MarkFlagRequired("authority-key")

	return cmd
}

func newTallyVerifyCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	return &cobra.Command{
		Use:   "verify [election-id]",
		Short: "Verify the election tally",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			electionID := args[0]

			// Initialize services
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			tallyService := service.NewTallyService(store)
			electionService := service.NewElectionService(store)

			// Verify tally
			valid, err := tallyService.VerifyTally(electionID)
			if err != nil {
				return fmt.Errorf("failed to verify tally: %w", err)
			}

			// Get election
			election, err := electionService.GetElection(electionID)
			if err != nil {
				return fmt.Errorf("failed to get election: %w", err)
			}

			if valid {
				fmt.Printf("✓ Election verification PASSED\n\n")
				fmt.Printf("Election: %s\n", election.Title)
				fmt.Printf("Status: All votes have valid zero-knowledge proofs\n")
				fmt.Printf("Homomorphic aggregation: Verified\n")
				fmt.Printf("\n✅ This election is cryptographically valid!\n")
			} else {
				fmt.Printf("✗ Election verification FAILED\n\n")
				fmt.Printf("Election: %s\n", election.Title)
				fmt.Printf("\n❌ This election has invalid proofs or aggregation!\n")
			}

			return nil
		},
	}
}
