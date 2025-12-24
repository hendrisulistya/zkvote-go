package commands

import (
	"fmt"
	"time"

	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/JoSoft/zkvote/internal/node"
	"github.com/spf13/cobra"
)

// NewNodeCmd creates the node command
func NewNodeCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "node",
		Short: "Manage node operations for distributed elections",
		Long:  `Import genesis, check status, and export votes for node voting.`,
	}

	cmd.AddCommand(newNodeImportCmd(dataDir))
	cmd.AddCommand(newNodeStatusCmd(dataDir))
	cmd.AddCommand(newNodeExportCmd(dataDir, dbDriver, dbDSN))

	return cmd
}

func newNodeImportCmd(dataDir *string) *cobra.Command {
	var (
		genesisFile string
		nodeID      string
		coordinator string
	)

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import genesis block for this region",
		Long:  `Import a genesis block and configure this instance as a node voting node.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Import genesis
			config, err := node.ImportGenesis(genesisFile, nodeID, coordinator, *dataDir)
			if err != nil {
				return fmt.Errorf("failed to import genesis: %w", err)
			}

			fmt.Printf("✓ Genesis imported successfully!\n\n")
			fmt.Printf("Node: %s (%s)\n", config.NodeName, config.NodeID)
			fmt.Printf("Election: %s\n", config.Genesis.Title)
			fmt.Printf("Coordinator: %s\n\n", config.Coordinator)

			fmt.Printf("Timeline:\n")
			fmt.Printf("  Voting Start: %s\n", config.Genesis.Timeline.VotingStart.Format("2006-01-02 15:04:05 MST"))
			fmt.Printf("  Voting End:   %s\n", config.Genesis.Timeline.VotingEnd.Format("2006-01-02 15:04:05 MST"))
			fmt.Printf("  Duration:     %d hours\n\n", config.Genesis.Timeline.VotingHours)

			// Show current phase
			now := time.Now()
			phase := config.Genesis.Timeline.GetCurrentPhase(now)
			fmt.Printf("Current Phase: %s\n\n", phase)

			switch phase {
			case genesis.PhasePreparation:
				remaining := config.Genesis.Timeline.TimeUntilVoting(now)
				fmt.Printf("⏳ Voting starts in %s\n", formatDuration(remaining))
				fmt.Printf("\n📋 Next steps:\n")
				fmt.Printf("  1. Register voters: zkvote voter register\n")
				fmt.Printf("  2. Wait for voting period to start\n")
			case genesis.PhaseVoting:
				remaining := config.Genesis.Timeline.TimeRemainingToVote(now)
				fmt.Printf("✅ Voting is OPEN (ends in %s)\n", formatDuration(remaining))
				fmt.Printf("\n📋 Actions available:\n")
				fmt.Printf("  - Cast votes: zkvote vote cast\n")
			case genesis.PhaseCollection:
				fmt.Printf("📦 Voting has ended\n")
				fmt.Printf("\n📋 Next steps:\n")
				fmt.Printf("  1. Export votes: zkvote node export\n")
				fmt.Printf("  2. Send export file to aggregation point\n")
			case genesis.PhaseCompleted:
				fmt.Printf("✅ Election completed\n")
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&genesisFile, "genesis", "genesis.json", "Genesis file")
	cmd.Flags().StringVar(&nodeID, "node-id", "", "Node ID (required)")
	cmd.Flags().StringVar(&coordinator, "coordinator", "", "Coordinator name")

	cmd.MarkFlagRequired("node-id")

	return cmd
}

func newNodeStatusCmd(dataDir *string) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show node status and timeline",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load node config
			config, err := node.LoadNodeConfig(*dataDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w\nHave you imported genesis? Run: zkvote node import", err)
			}

			now := time.Now()
			phase := config.Genesis.Timeline.GetCurrentPhase(now)

			fmt.Printf("Node Status\n")
			fmt.Printf("═══════════════════════════════════════\n\n")

			fmt.Printf("Node:       %s (%s)\n", config.NodeName, config.NodeID)
			fmt.Printf("Election:   %s\n", config.Genesis.Title)
			fmt.Printf("Candidates: %d\n", len(config.Genesis.Candidates))
			fmt.Printf("Coordinator: %s\n\n", config.Coordinator)

			fmt.Printf("Current Phase: %s\n\n", phase)

			fmt.Printf("Timeline:\n")
			fmt.Printf("  Genesis:     %s\n", config.Genesis.Timeline.GenesisTime.Format("2006-01-02 15:04:05 MST"))
			fmt.Printf("  Voting Start: %s", config.Genesis.Timeline.VotingStart.Format("2006-01-02 15:04:05 MST"))

			if phase == genesis.PhasePreparation {
				remaining := config.Genesis.Timeline.TimeUntilVoting(now)
				fmt.Printf(" (in %s)\n", formatDuration(remaining))
			} else {
				fmt.Printf("\n")
			}

			fmt.Printf("  Voting End:   %s", config.Genesis.Timeline.VotingEnd.Format("2006-01-02 15:04:05 MST"))

			if phase == genesis.PhaseVoting {
				remaining := config.Genesis.Timeline.TimeRemainingToVote(now)
				fmt.Printf(" (in %s)\n", formatDuration(remaining))
			} else {
				fmt.Printf("\n")
			}

			fmt.Printf("\n")

			// Check if can vote now
			canVote, message := node.CanVoteNow(config)
			if canVote {
				fmt.Printf("✅ %s\n", message)
			} else {
				fmt.Printf("⏸️  %s\n", message)
			}

			// Show candidates
			fmt.Printf("\nCandidates:\n")
			for _, candidate := range config.Genesis.Candidates {
				fmt.Printf("  %d. %s\n", candidate.ID, candidate.Name)
			}

			return nil
		},
	}
}

func newNodeExportCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export node votes",
		Long:  `Export all votes from this node for aggregation.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load node config
			config, err := node.LoadNodeConfig(*dataDir)
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			// Check if voting has ended
			now := time.Now()
			if now.Before(config.Genesis.Timeline.VotingEnd) {
				return fmt.Errorf("cannot export: voting is still in progress (ends %s)",
					config.Genesis.Timeline.VotingEnd.Format("2006-01-02 15:04:05 MST"))
			}

			// Initialize storage
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			// Export votes
			fmt.Printf("Exporting votes from %s...\n\n", config.NodeName)

			export, err := node.ExportVotes(config, store, output)
			if err != nil {
				return fmt.Errorf("failed to export votes: %w", err)
			}

			// Print summary
			fmt.Printf("✓ Export completed successfully!\n\n")
			fmt.Printf("Node: %s\n", export.NodeID)
			fmt.Printf("Election: %s\n", export.ElectionID)
			fmt.Printf("Total Votes: %d\n", export.Stats.TotalVotes)
			fmt.Printf("Registered Voters: %d\n", export.Stats.RegisteredVoters)
			fmt.Printf("Turnout: %.1f%%\n\n", export.Stats.Turnout)

			fmt.Printf("Verification:\n")
			if export.Verification.AllProofsValid {
				fmt.Printf("  ✓ All proofs valid\n")
			} else {
				fmt.Printf("  ✗ Some proofs invalid\n")
			}

			if export.Verification.NoDoubleVoting {
				fmt.Printf("  ✓ No double voting\n")
			} else {
				fmt.Printf("  ✗ Double voting detected\n")
			}

			fmt.Printf("  ✓ Merkle root: %s\n\n", export.Verification.MerkleRoot[:16]+"...")

			fmt.Printf("Export saved to: %s\n\n", output)
			fmt.Printf("📦 Next step: Send this file to the aggregation point\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (default: <node-id>-votes.zkv)")

	return cmd
}
