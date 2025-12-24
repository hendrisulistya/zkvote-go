package commands

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/JoSoft/zkvote/internal/crypto"
	"github.com/JoSoft/zkvote/internal/genesis"
	"github.com/spf13/cobra"
)

// NewGenesisCmd creates the genesis command
func NewGenesisCmd(dataDir *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "genesis",
		Short: "Manage genesis blocks for distributed elections",
		Long:  `Create, verify, and manage genesis blocks for offline distributed elections.`,
	}

	cmd.AddCommand(newGenesisCreateCmd(dataDir))
	cmd.AddCommand(newGenesisVerifyCmd(dataDir))
	cmd.AddCommand(newGenesisGenerateSharesCmd(dataDir))
	cmd.AddCommand(newGenesisStatusCmd(dataDir))

	return cmd
}

func newGenesisCreateCmd(dataDir *string) *cobra.Command {
	var (
		title            string
		description      string
		candidates       string
		nodesFile        string
		votingStart      string // RFC3339 format timestamp
		votingHours      int
		aggregationHours int
		output           string
	)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new genesis block",
		Long:  `Create a genesis block for a distributed election with flexible timeline.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Parse candidates
			candidateList := parseCandidates(candidates)
			if len(candidateList) < 2 {
				return fmt.Errorf("at least 2 candidates are required")
			}

			// Parse nodes from CSV
			nodes, err := parseNodesCSV(nodesFile)
			if err != nil {
				return fmt.Errorf("failed to parse nodes: %w", err)
			}

			// Parse voting start time
			votingStartTime, err := time.Parse(time.RFC3339, votingStart)
			if err != nil {
				return fmt.Errorf("invalid voting start time (use RFC3339 format, e.g., 2024-01-15T10:00:00Z): %w", err)
			}

			// Generate election ID
			electionID := fmt.Sprintf("election-%d", time.Now().Unix())

			// Create genesis config
			config := genesis.CreateGenesisConfig{
				ElectionID:       electionID,
				Title:            title,
				Description:      description,
				Candidates:       candidateList,
				Nodes:            nodes,
				VotingStart:      votingStartTime,
				VotingHours:      votingHours,
				AggregationHours: aggregationHours,
				Trustees:         createDefaultTrustees(), // Create 5 default trustees
				Threshold:        3,                       // Default 3-of-5
			}

			// Create genesis block
			gen, authorityKeys, err := genesis.CreateGenesis(config)
			if err != nil {
				return fmt.Errorf("failed to create genesis: %w", err)
			}

			// Save genesis
			if err := genesis.SaveGenesis(gen, output); err != nil {
				return fmt.Errorf("failed to save genesis: %w", err)
			}

			// Save authority keys
			authorityKeyFile := filepath.Join(*dataDir, fmt.Sprintf("authority_%s.key", electionID))
			if err := crypto.SaveAuthorityKeysToFile(authorityKeys, authorityKeyFile); err != nil {
				return fmt.Errorf("failed to save authority keys: %w", err)
			}

			// Print summary
			fmt.Printf("✓ Genesis block created successfully!\n\n")
			fmt.Printf("Election ID: %s\n", gen.ElectionID)
			fmt.Printf("Title: %s\n", gen.Title)
			fmt.Printf("Candidates: %d\n", len(gen.Candidates))
			fmt.Printf("Nodes: %d\n\n", len(gen.Nodes))

			fmt.Printf("Timeline:\n")
			fmt.Printf("  Genesis Time: %s\n", gen.Timeline.GenesisTime.Format(time.RFC3339))
			fmt.Printf("  Voting Start: %s\n", gen.Timeline.VotingStart.Format(time.RFC3339))
			fmt.Printf("  Voting Duration: %d hours\n", gen.Timeline.VotingHours)
			fmt.Printf("  Voting End: %s\n", gen.Timeline.VotingEnd.Format(time.RFC3339))
			fmt.Printf("  Aggregation: %d hours\n", gen.Timeline.AggregationHours)
			fmt.Printf("  Aggregation End: %s\n\n", gen.Timeline.AggregationEnd.Format(time.RFC3339))

			fmt.Printf("Files created:\n")
			fmt.Printf("  Genesis: %s\n", output)
			fmt.Printf("  Authority Keys: %s\n\n", authorityKeyFile)

			fmt.Printf("⚠️  Next steps:\n")
			fmt.Printf("  1. Generate trustee shares: zkvote genesis generate-shares\n")
			fmt.Printf("  2. Distribute genesis to all %d nodes\n", len(gen.Nodes))
			fmt.Printf("  3. Keep authority keys secure!\n")

			return nil
		},
	}

	cmd.Flags().StringVarP(&title, "title", "t", "", "Election title (required)")
	cmd.Flags().StringVarP(&description, "description", "d", "", "Election description")
	cmd.Flags().StringVarP(&candidates, "candidates", "c", "", "Comma-separated candidates (required)")
	cmd.Flags().StringVar(&nodesFile, "nodes", "", "CSV file with nodes (required)")
	cmd.Flags().StringVar(&votingStart, "voting-start", "", "Voting start time in RFC3339 format (required), e.g., 2024-01-15T10:00:00Z")
	cmd.Flags().IntVar(&votingHours, "voting-hours", 8, "Hours for voting period")
	cmd.Flags().IntVar(&aggregationHours, "aggregation-hours", 24, "Hours for aggregation period")
	cmd.Flags().StringVarP(&output, "output", "o", "genesis.json", "Output file")

	cmd.MarkFlagRequired("title")
	cmd.MarkFlagRequired("candidates")
	cmd.MarkFlagRequired("nodes")
	cmd.MarkFlagRequired("voting-start")

	return cmd
}

func newGenesisVerifyCmd(dataDir *string) *cobra.Command {
	return &cobra.Command{
		Use:   "verify [genesis-file]",
		Short: "Verify a genesis block",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			genesisFile := args[0]

			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			// Verify genesis
			if err := genesis.VerifyGenesis(gen); err != nil {
				fmt.Printf("✗ Genesis verification FAILED\n")
				return fmt.Errorf("verification failed: %w", err)
			}

			fmt.Printf("✓ Genesis verification PASSED\n\n")
			fmt.Printf("Election: %s\n", gen.Title)
			fmt.Printf("Genesis Hash: %s\n", gen.GenesisHash)
			fmt.Printf("Candidates: %d\n", len(gen.Candidates))
			fmt.Printf("Nodes: %d\n", len(gen.Nodes))
			fmt.Printf("Threshold: %d of %d\n", gen.Crypto.ThresholdScheme.RequiredThreshold, gen.Crypto.ThresholdScheme.TotalTrustees)

			return nil
		},
	}
}

func newGenesisGenerateSharesCmd(dataDir *string) *cobra.Command {
	var (
		genesisFile string
		outputDir   string
	)

	cmd := &cobra.Command{
		Use:   "generate-shares",
		Short: "Generate trustee key shares",
		Long:  `Generate and split authority keys among trustees using Shamir's Secret Sharing.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			// Load authority keys
			authorityKeyFile := filepath.Join(*dataDir, fmt.Sprintf("authority_%s.key", gen.ElectionID))
			authorityKeys, err := crypto.LoadAuthorityKeysFromFile(authorityKeyFile)
			if err != nil {
				return fmt.Errorf("failed to load authority keys: %w", err)
			}

			// Generate trustee shares
			shares, err := genesis.GenerateTrusteeShares(gen, authorityKeys)
			if err != nil {
				return fmt.Errorf("failed to generate shares: %w", err)
			}

			// Create output directory
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return fmt.Errorf("failed to create output directory: %w", err)
			}

			// Save each share
			fmt.Printf("Generating %d trustee shares...\n\n", len(shares))
			for _, share := range shares {
				filename := filepath.Join(outputDir, fmt.Sprintf("%s.share", share.TrusteeID))
				if err := genesis.SaveTrusteeShare(share, filename); err != nil {
					return fmt.Errorf("failed to save share for %s: %w", share.TrusteeID, err)
				}
				fmt.Printf("✓ %s → %s\n", share.TrusteeID, filename)
			}

			fmt.Printf("\n✓ Generated %d shares (threshold: %d)\n", len(shares), gen.Crypto.ThresholdScheme.RequiredThreshold)
			fmt.Printf("\n⚠️  Distribute shares securely to trustees!\n")
			fmt.Printf("⚠️  Any %d shares can reconstruct the authority key.\n", gen.Crypto.ThresholdScheme.RequiredThreshold)

			return nil
		},
	}

	cmd.Flags().StringVar(&genesisFile, "genesis", "genesis.json", "Genesis file")
	cmd.Flags().StringVar(&outputDir, "output-dir", "trustee-shares", "Output directory for shares")

	return cmd
}

func newGenesisStatusCmd(dataDir *string) *cobra.Command {
	return &cobra.Command{
		Use:   "status [genesis-file]",
		Short: "Show genesis timeline status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			genesisFile := args[0]

			// Load genesis
			gen, err := genesis.LoadGenesis(genesisFile)
			if err != nil {
				return fmt.Errorf("failed to load genesis: %w", err)
			}

			now := time.Now()
			phase := gen.Timeline.GetCurrentPhase(now)

			fmt.Printf("Genesis Status: %s\n\n", gen.Title)
			fmt.Printf("Current Phase: %s\n\n", phase)

			fmt.Printf("Timeline:\n")
			fmt.Printf("  Genesis Created: %s\n", gen.Timeline.GenesisTime.Format("2006-01-02 15:04:05 MST"))
			fmt.Printf("  Voting Starts:   %s", gen.Timeline.VotingStart.Format("2006-01-02 15:04:05 MST"))

			if phase == genesis.PhasePreparation {
				remaining := gen.Timeline.TimeUntilVoting(now)
				fmt.Printf(" (in %s)\n", formatDuration(remaining))
			} else {
				fmt.Printf("\n")
			}

			fmt.Printf("  Voting Ends:     %s", gen.Timeline.VotingEnd.Format("2006-01-02 15:04:05 MST"))

			if phase == genesis.PhaseVoting {
				remaining := gen.Timeline.TimeRemainingToVote(now)
				fmt.Printf(" (in %s)\n", formatDuration(remaining))
			} else {
				fmt.Printf("\n")
			}

			fmt.Printf("  Aggregation Ends: %s\n\n", gen.Timeline.AggregationEnd.Format("2006-01-02 15:04:05 MST"))

			// Show what can be done now
			fmt.Printf("Current Actions:\n")
			switch phase {
			case genesis.PhasePreparation:
				fmt.Printf("  ✓ Distribute genesis to nodes\n")
				fmt.Printf("  ✓ Register voters\n")
				fmt.Printf("  ✗ Voting not yet started\n")
			case genesis.PhaseVoting:
				fmt.Printf("  ✓ Cast votes\n")
				fmt.Printf("  ✗ Registration closed\n")
			case genesis.PhaseCollection:
				fmt.Printf("  ✓ Export node votes\n")
				fmt.Printf("  ✓ Collect exports\n")
				fmt.Printf("  ✗ Voting closed\n")
			case genesis.PhaseCompleted:
				fmt.Printf("  ✓ Aggregate votes\n")
				fmt.Printf("  ✓ Compute tally\n")
			}

			return nil
		},
	}
}

// Helper functions

func parseCandidates(candidatesStr string) []genesis.Candidate {
	names := parseCommaSeparated(candidatesStr)
	candidates := make([]genesis.Candidate, len(names))
	for i, name := range names {
		candidates[i] = genesis.Candidate{
			ID:   i,
			Name: name,
		}
	}
	return candidates
}

func parseNodesCSV(filename string) ([]genesis.Node, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("nodes file must have header and at least one region")
	}

	// Skip header
	nodes := make([]genesis.Node, 0, len(records)-1)
	for i := 1; i < len(records); i++ {
		record := records[i]
		if len(record) < 3 {
			continue
		}

		expectedVoters, _ := strconv.Atoi(record[2])
		nodes = append(nodes, genesis.Node{
			ID:             record[0],
			Name:           record[1],
			ExpectedVoters: expectedVoters,
		})
	}

	return nodes, nil
}

func parseCommaSeparated(s string) []string {
	var result []string
	for _, item := range splitAndTrim(s, ",") {
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

func splitAndTrim(s, sep string) []string {
	parts := []string{}
	for _, part := range splitString(s, sep) {
		trimmed := trimSpace(part)
		parts = append(parts, trimmed)
	}
	return parts
}

func splitString(s, sep string) []string {
	// Simple split implementation
	var result []string
	current := ""
	for _, ch := range s {
		if string(ch) == sep {
			result = append(result, current)
			current = ""
		} else {
			current += string(ch)
		}
	}
	result = append(result, current)
	return result
}

func trimSpace(s string) string {
	start := 0
	end := len(s)

	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}

	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}

	return s[start:end]
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 24 {
		days := hours / 24
		hours = hours % 24
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

func createDefaultTrustees() []genesis.TrusteeInfo {
	return []genesis.TrusteeInfo{
		{ID: "trustee-1", Name: "Internal Representative 1", Role: "internal"},
		{ID: "trustee-2", Name: "Internal Representative 2", Role: "internal"},
		{ID: "trustee-3", Name: "Independent Observer 1", Role: "independent"},
		{ID: "trustee-4", Name: "Independent Observer 2", Role: "independent"},
		{ID: "trustee-5", Name: "Independent Observer 3", Role: "independent"},
	}
}
