package commands

import (
	"fmt"
	"path/filepath"

	"github.com/JoSoft/zkvote/internal/aggregation"
	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/spf13/cobra"
)

// NewAggregateCmd creates the aggregate command
func NewAggregateCmd(dataDir *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "aggregate",
		Short: "Aggregate votes from multiple nodes",
		Long:  `Verify and combine vote exports from all nodes for final tallying.`,
	}

	cmd.AddCommand(newAggregateVerifyCmd(dataDir))
	cmd.AddCommand(newAggregateCombineCmd(dataDir))

	return cmd
}

func newAggregateVerifyCmd(dataDir *string) *cobra.Command {
	var genesisFile string

	cmd := &cobra.Command{
		Use:   "verify [export-files...]",
		Short: "Verify node exports before aggregation",
		Long:  `Verify that all node exports are valid and ready for aggregation.`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			exportFiles := args

			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			fmt.Printf("Verifying %d node export(s)...\n\n", len(exportFiles))

			// Verify all exports
			if err := aggregation.VerifyNodeExports(gen, exportFiles); err != nil {
				fmt.Printf("✗ Verification FAILED\n")
				return err
			}

			fmt.Printf("✓ All exports verified successfully!\n\n")
			fmt.Printf("Verified:\n")
			for _, file := range exportFiles {
				basename := filepath.Base(file)
				fmt.Printf("  ✓ %s\n", basename)
			}

			fmt.Printf("\n✅ Ready for aggregation\n")

			return nil
		},
	}

	cmd.Flags().StringVar(&genesisFile, "genesis", "genesis.json", "Genesis file")

	return cmd
}

func newAggregateCombineCmd(dataDir *string) *cobra.Command {
	var (
		genesisFile string
		output      string
	)

	cmd := &cobra.Command{
		Use:   "combine [export-files...]",
		Short: "Combine node exports into aggregated votes",
		Long:  `Combine all node exports, verify integrity, and create aggregated vote file.`,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			exportFiles := args

			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			fmt.Printf("Aggregating votes from %d node(s)...\n\n", len(exportFiles))

			// Combine exports
			aggregated, stats, err := aggregation.CombineNodeExports(gen, exportFiles)
			if err != nil {
				fmt.Printf("✗ Aggregation FAILED\n")
				return err
			}

			// Save aggregated votes
			if err := aggregation.SaveAggregatedVotes(aggregated, output); err != nil {
				return fmt.Errorf("failed to save aggregated votes: %w", err)
			}

			// Print summary
			fmt.Printf("✓ Aggregation completed successfully!\n\n")

			fmt.Printf("Election: %s\n", aggregated.ElectionID)
			fmt.Printf("Total Nodes: %d\n", aggregated.TotalNodes)
			fmt.Printf("Nodes Processed: %d\n", stats.NodesProcessed)
			fmt.Printf("Total Votes: %d\n\n", aggregated.TotalVotes)

			// Show node breakdown
			fmt.Printf("Node Breakdown:\n")
			for _, nodeID := range aggregated.NodesIncluded {
				nodeStat := stats.NodeStats[nodeID]
				status := "✓"
				if !nodeStat.AllProofsValid {
					status = "⚠"
				}
				fmt.Printf("  %s %s: %d votes (%.1f%% turnout)\n",
					status, nodeStat.NodeName, nodeStat.Votes, nodeStat.Turnout)
			}

			fmt.Printf("\nVerification:\n")
			if stats.InvalidProofs > 0 {
				fmt.Printf("  ⚠ %d node(s) with invalid proofs\n", stats.InvalidProofs)
			} else {
				fmt.Printf("  ✓ All proofs valid\n")
			}

			if stats.DuplicatesFound > 0 {
				fmt.Printf("  ✗ %d duplicate voter(s) found\n", stats.DuplicatesFound)
			} else {
				fmt.Printf("  ✓ No duplicate voters\n")
			}

			fmt.Printf("  ✓ Global Merkle root: %s\n\n", aggregated.GlobalMerkleRoot[:16]+"...")

			fmt.Printf("Aggregated votes saved to: %s\n\n", output)
			fmt.Printf("📊 Next step: Compute tally with threshold trustees\n")
			fmt.Printf("   Command: zkvote tally partial --aggregated %s\n", output)

			return nil
		},
	}

	cmd.Flags().StringVar(&genesisFile, "genesis", "genesis.json", "Genesis file")
	cmd.Flags().StringVarP(&output, "output", "o", "aggregated-votes.zkv", "Output file")

	return cmd
}
