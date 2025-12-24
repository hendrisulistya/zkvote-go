package commands

import (
	"github.com/JoSoft/zkvote/internal/api"
	"github.com/JoSoft/zkvote/internal/service"
	"github.com/spf13/cobra"
)

// NewServerCmd creates the server command
func NewServerCmd(dataDir, dbDriver, dbDSN *string) *cobra.Command {
	var port string

	cmd := &cobra.Command{
		Use:   "server",
		Short: "Start the REST API server",
		Long:  `Start the HTTP server to provide REST API access to the voting system.`,
	}

	startCmd := &cobra.Command{
		Use:   "start",
		Short: "Start the server",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Initialize storage
			store, err := getStorage(*dbDriver, *dbDSN, *dataDir)
			if err != nil {
				return err
			}

			// Initialize services
			electionService := service.NewElectionService(store)
			votingService := service.NewVotingService(store)
			tallyService := service.NewTallyService(store)

			// Create and start server
			server := api.NewServer(electionService, votingService, tallyService, port)
			return server.Start()
		},
	}

	startCmd.Flags().StringVarP(&port, "port", "p", "8080", "Server port")

	cmd.AddCommand(startCmd)

	return cmd
}
