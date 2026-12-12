package main

import (
	"fmt"
	"os"

	log "github.com/kosli-dev/cli/internal/logger"
	"github.com/kosli-dev/cli/internal/requests"
	"github.com/spf13/cobra"
	_ "k8s.io/client-go/plugin/pkg/client/auth"
)

var (
	logger         *log.Logger
	kosliClient    *requests.Client
	newKosliClient = requests.NewKosliClient
)

func init() {
	logger = log.NewStandardLogger()
	// needed for some tests, actual CLI client is initialized in root.go
	kosliClient, _ = newKosliClient("", 3, false, logger)
}

func main() {
	var err error
	if getMultiOpts().runsPerHost() {
		var output, errOutput string
		output, errOutput, err = runMultiHost(os.Args)
		_, _ = fmt.Fprint(logger.ErrOut, errOutput)
		fmt.Print(output)
	} else {
		var cmd *cobra.Command
		cmd, err = newRootCmd(logger.Out, logger.ErrOut, os.Args[1:])
		if err == nil {
			err = innerMain(cmd, os.Args)
		}
	}
	if code, ok := buildExitCode(err); ok {
		_, _ = fmt.Fprintf(logger.ErrOut, "Error: %s\n", err)
		os.Exit(code)
	}
	if err != nil {
		logger.Error("%s", err.Error())
	}
}
