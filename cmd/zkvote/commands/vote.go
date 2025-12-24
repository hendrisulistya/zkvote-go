package commands

import (
	"fmt"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/service"
	"github.com/spf13/cobra"
)

// NewVoteCmd creates the vote command
func NewVoteCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vote",
		Short: "Cast and verify votes",
		Long:  `Cast votes with zero-knowledge proofs and verify vote validity.`,
	}

	cmd.AddCommand(newVoteCastCmd(dataDir, dbDriver, dbDSN))
	cmd.AddCommand(newVoteVerifyCmd(dataDir, dbDriver, dbDSN))

	return cmd
}

func newVoteCastCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var (
		voterID string
		keyFile string
	)

	cmd := &cobra.Command{
		Use:   "cast [election-id] [candidate-index]",
		Short: "Cast a vote",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			electionID := args[0]
			var candidateIndex int
			fmt.Sscanf(args[1], "%d", &candidateIndex)

			// Load key pair (for verification)
			_, err := crypto.LoadKeyPairFromFile(keyFile)
			if err != nil {
				return fmt.Errorf("failed to load key pair: %w", err)
			}

			// Initialize services
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			votingService := service.NewVotingService(store)
			electionService := service.NewElectionService(store)

			// Get election to show candidate name
			election, err := electionService.GetElection(electionID)
			if err != nil {
				return fmt.Errorf("failed to get election: %w", err)
			}

			if candidateIndex < 0 || candidateIndex >= len(election.Candidates) {
				return fmt.Errorf("invalid candidate index (must be 0-%d)", len(election.Candidates)-1)
			}

			// Cast vote
			vote, err := votingService.CastVote(electionID, voterID, candidateIndex)
			if err != nil {
				return fmt.Errorf("failed to cast vote: %w", err)
			}

			fmt.Printf("✓ Vote cast successfully!\n\n")
			fmt.Printf("Vote ID: %s\n", vote.ID)
			fmt.Printf("Candidate: %s\n", election.Candidates[candidateIndex])
			fmt.Printf("Timestamp: %s\n", vote.Timestamp.Format("2006-01-02 15:04:05"))
			fmt.Printf("\n🔒 Your vote is encrypted and anonymous.\n")
			fmt.Printf("💡 Vote ID can be used to verify your vote was counted.\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&voterID, "voter-id", "v", "", "Voter ID (from registration)")
	cmd.Flags().StringVarP(&keyFile, "key", "k", "voter.key", "Voter key file")
	cmd.MarkFlagRequired("voter-id")

	return cmd
}

func newVoteVerifyCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	return &cobra.Command{
		Use:   "verify [vote-id]",
		Short: "Verify a vote's zero-knowledge proof",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			voteID := args[0]

			// Initialize services
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			votingService := service.NewVotingService(store)

			// Verify vote
			valid, err := votingService.VerifyVote(voteID)
			if err != nil {
				return fmt.Errorf("failed to verify vote: %w", err)
			}

			if valid {
				fmt.Printf("✓ Vote verification PASSED\n\n")
				fmt.Printf("Vote ID: %s\n", voteID)
				fmt.Printf("Status: Valid zero-knowledge proof\n")
				fmt.Printf("\n✅ This vote is cryptographically valid.\n")
			} else {
				fmt.Printf("✗ Vote verification FAILED\n\n")
				fmt.Printf("Vote ID: %s\n", voteID)
				fmt.Printf("Status: Invalid zero-knowledge proof\n")
				fmt.Printf("\n❌ This vote has an invalid proof!\n")
			}

			return nil
		},
	}
}
