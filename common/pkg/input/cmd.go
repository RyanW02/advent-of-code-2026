package input

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func ParseCommand[T any](inputParser func(string) (T, error)) T {
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}

	name := filepath.Base(exe)

	var input T
	root := &cobra.Command{
		Use:     fmt.Sprintf("%s [input file]", name),
		Short:   "Process an input file to generate a solution",
		Example: fmt.Sprintf("%s input.txt", name),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			inputFile := args[0]
			data, err := os.ReadFile(inputFile)
			if err != nil {
				return fmt.Errorf("Error reading input file: %v\n", err)
			}

			input, err = inputParser(string(data))
			if err != nil {
				return fmt.Errorf("Error processing input file: %v\n", err)
			}

			return nil
		},
	}

	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing command: %v\n", err)
		os.Exit(1)
	}

	return input
}
