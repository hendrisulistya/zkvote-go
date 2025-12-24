/*
 * ZK Vote - Zero-Knowledge Voting System
 * Copyright (c) 2024 JoSoft
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 */

package main

import (
	"fmt"
	"os"

	"github.com/JoSoft/zkvote/cmd/zkvote/commands"
	"github.com/spf13/cobra"
)

var (
	dataDir  string
	dbDriver string
	dbDSN    string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "zkvote",
		Short: "Zero-Knowledge Voting System",
		Long:  `A secure voting system using zero-knowledge proofs for privacy and verifiability.`,
	}

	// Global flags
	rootCmd.PersistentFlags().StringVar(&dataDir, "data-dir", "./data", "Data directory for storage")
	rootCmd.PersistentFlags().StringVar(&dbDriver, "db-driver", "sqlite3", "Database driver (sqlite3, postgres, mysql)")
	rootCmd.PersistentFlags().StringVar(&dbDSN, "db-dsn", "", "Database connection string (default: file:./data/zkvote.db for SQLite)")

	// Add commands
	rootCmd.AddCommand(commands.NewElectionCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewVoterCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewVoteCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewTallyCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewServerCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewGenesisCmd(&dataDir))
	rootCmd.AddCommand(commands.NewNodeCmd(&dataDir, &dbDriver, &dbDSN))
	rootCmd.AddCommand(commands.NewAggregateCmd(&dataDir))
	rootCmd.AddCommand(commands.NewThresholdTallyCmd(&dataDir))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
