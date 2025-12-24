package commands

import (
	"fmt"

	"github.com/JoSoft/zkvote/internal/aggregation"
	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/JoSoft/zkvote/internal/tally"
	"github.com/spf13/cobra"
)

// NewThresholdTallyCmd creates the threshold tally command
func NewThresholdTallyCmd(dataDir *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "threshold",
		Short: "Threshold tallying operations",
		Long:  `Compute partial tallies and combine them using threshold cryptography.`,
	}

	cmd.AddCommand(newThresholdPartialCmd(dataDir))
	cmd.AddCommand(newThresholdFinalizeCmd(dataDir))

	return cmd
}

func newThresholdPartialCmd(dataDir *string) *cobra.Command {
	var (
		aggregatedFile string
		trusteeShare   string
		trusteeID      string
		output         string
	)

	cmd := &cobra.Command{
		Use:   "partial",
		Short: "Compute partial tally with trustee share",
		Long:  `Each trustee computes a partial decryption using their key share.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load aggregated votes
			aggregated, err := aggregation.LoadAggregatedVotes(aggregatedFile)
			if err != nil {
				return fmt.Errorf("failed to load aggregated votes: %w", err)
			}

			// Load trustee share
			share, err := genesis.LoadTrusteeShare(trusteeShare)
			if err != nil {
				return fmt.Errorf("failed to load trustee share: %w", err)
			}

			fmt.Printf("Computing partial tally for trustee %s...\n\n", trusteeID)

			// Compute partial tally
			partial, err := tally.ComputePartialTally(aggregated, share.Share, trusteeID)
			if err != nil {
				return fmt.Errorf("failed to compute partial tally: %w", err)
			}

			// Save partial tally
			if err := tally.SavePartialTally(partial, output); err != nil {
				return fmt.Errorf("failed to save partial tally: %w", err)
			}

			fmt.Printf("✓ Partial tally computed successfully!\n\n")
			fmt.Printf("Trustee: %s\n", partial.TrusteeID)
			fmt.Printf("Share ID: %d\n", partial.ShareID)
			fmt.Printf("Election: %s\n", partial.ElectionID)
			fmt.Printf("Saved to: %s\n\n", output)

			fmt.Printf("📤 Send this file to the aggregation coordinator\n")
			fmt.Printf("   They need %d partial tallies to compute final results\n", 3)

			return nil
		},
	}

	cmd.Flags().StringVar(&aggregatedFile, "aggregated", "aggregated-votes.zkv", "Aggregated votes file")
	cmd.Flags().StringVar(&trusteeShare, "trustee-share", "", "Trustee share file (required)")
	cmd.Flags().StringVar(&trusteeID, "trustee-id", "", "Trustee ID (required)")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: partial-<trustee-id>.json)")

	cmd.MarkFlagRequired("trustee-share")
	cmd.MarkFlagRequired("trustee-id")

	return cmd
}

func newThresholdFinalizeCmd(dataDir *string) *cobra.Command {
	var (
		genesisFile    string
		aggregatedFile string
		output         string
	)

	cmd := &cobra.Command{
		Use:   "finalize [partial-tally-files...]",
		Short: "Finalize tally from partial tallies",
		Long:  `Combine partial tallies from trustees to compute final results (requires 3 minimum).`,
		Args:  cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			partialFiles := args

			if len(partialFiles) < 3 {
				return fmt.Errorf("need at least 3 partial tallies, got %d", len(partialFiles))
			}

			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			// Load aggregated votes
			aggregated, err := aggregation.LoadAggregatedVotes(aggregatedFile)
			if err != nil {
				return fmt.Errorf("failed to load aggregated votes: %w", err)
			}

			fmt.Printf("Finalizing tally with %d partial tallies...\n\n", len(partialFiles))

			// Compute final tally
			finalTally, err := tally.ComputeFinalTally(gen, aggregated, partialFiles)
			if err != nil {
				return fmt.Errorf("failed to compute final tally: %w", err)
			}

			// Save final tally
			if err := tally.SaveFinalTally(finalTally, output); err != nil {
				return fmt.Errorf("failed to save final tally: %w", err)
			}

			// Print results
			fmt.Printf("✓ Final tally computed successfully!\n\n")
			fmt.Printf("═══════════════════════════════════════\n")
			fmt.Printf("  ELECTION RESULTS\n")
			fmt.Printf("═══════════════════════════════════════\n\n")

			fmt.Printf("Election: %s\n", gen.Title)
			fmt.Printf("Total Votes: %d\n", finalTally.TotalVotes)
			fmt.Printf("Trustees Used: %d of %d\n", len(finalTally.TrusteesUsed), gen.Crypto.ThresholdScheme.TotalTrustees)
			fmt.Printf("  - %v\n\n", finalTally.TrusteesUsed)

			fmt.Printf("Results:\n")
			for i, candidate := range gen.Candidates {
				votes := finalTally.Results[i]
				percentage := 0.0
				if finalTally.TotalVotes > 0 {
					percentage = float64(votes) / float64(finalTally.TotalVotes) * 100
				}
				fmt.Printf("  %d. %s: %d votes (%.1f%%)\n", i+1, candidate.Name, votes, percentage)
			}

			fmt.Printf("\nVerification:\n")
			fmt.Printf("  Global Merkle Root: %s\n", finalTally.GlobalMerkleRoot[:16]+"...")
			fmt.Printf("  Computed At: %s\n\n", finalTally.ComputedAt.Format("2006-01-02 15:04:05 MST"))

			fmt.Printf("Results saved to: %s\n", output)

			return nil
		},
	}

	cmd.Flags().StringVar(&genesisFile, "genesis", "genesis.json", "Genesis file")
	cmd.Flags().StringVar(&aggregatedFile, "aggregated", "aggregated-votes.zkv", "Aggregated votes file")
	cmd.Flags().StringVarP(&output, "output", "o", "final-tally.json", "Output file")

	return cmd
}
