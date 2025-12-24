package commands

import (
	"fmt"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/spf13/cobra"
)

// NewVoterCmd creates the voter command
func NewVoterCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "voter",
		Short: "Manage voters",
		Long:  `Generate keys and register voters.`,
	}

	cmd.AddCommand(newVoterKeygenCmd(dataDir))
	cmd.AddCommand(newVoterRegisterCmd(dataDir, dbDriver, dbDSN))

	return cmd
}

func newVoterKeygenCmd(dataDir *string) *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "keygen",
		Short: "Generate a voter key pair",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Generate key pair
			keyPair, err := crypto.GenerateVoterKeyPair()
			if err != nil {
				return fmt.Errorf("failed to generate key pair: %w", err)
			}

			// Save to file
			if err := crypto.SaveKeyPairToFile(keyPair, output); err != nil {
				return fmt.Errorf("failed to save key pair: %w", err)
			}

			fmt.Printf("✓ Voter key pair generated successfully!\n\n")
			fmt.Printf("Public Key: %s\n", keyPair.GetPublicKeyString())
			fmt.Printf("Key file saved to: %s\n", output)
			fmt.Printf("⚠️  Keep this file secure! You'll need it to vote.\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "voter.key", "Output file for the key pair")

	return cmd
}

func newVoterRegisterCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var keyFile string

	cmd := &cobra.Command{
		Use:   "register [election-id]",
		Short: "Register as a voter in an election",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			electionID := args[0]

			// Load key pair
			keyPair, err := crypto.LoadKeyPairFromFile(keyFile)
			if err != nil {
				return fmt.Errorf("failed to load key pair: %w", err)
			}

			// Initialize storage
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			electionService := initElectionService(store)

			// Register voter
			voter, err := electionService.RegisterVoter(electionID, keyPair.PublicKey)
			if err != nil {
				return fmt.Errorf("failed to register voter: %w", err)
			}

			fmt.Printf("✓ Voter registered successfully!\n\n")
			fmt.Printf("Voter ID: %s\n", voter.ID)
			fmt.Printf("Election ID: %s\n", voter.ElectionID)
			fmt.Printf("Registered at: %s\n", voter.RegisteredAt.Format("2006-01-02 15:04:05"))
			fmt.Printf("\n💡 Save your Voter ID to cast your vote!\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&keyFile, "key", "k", "voter.key", "Voter key file")
	cmd.MarkFlagRequired("key")

	return cmd
}
