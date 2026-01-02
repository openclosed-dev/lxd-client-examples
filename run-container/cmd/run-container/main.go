package main

import (
	"fmt"
	"log/slog"
	"os"

	"run-container/internal/lxc"

	"github.com/openclosed-dev/slogan/appinsights"
)

func main() {

	connectionString := os.Getenv("APPLICATIONINSIGHTS_CONNECTION_STRING")

	handler, err := appinsights.NewHandler(connectionString, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer handler.Close()

	logger := slog.New(handler)
	slog.SetDefault(logger)

	err = runContainer("ubuntu-cui", "test")
	if err != nil {
		slog.Error("Failed", "error", err)
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	slog.Info("Succeeded")
}

func runContainer(aliasName string, containerName string) error {

	conn, err := lxc.ConnectLocal()
	if err != nil {
		return err
	}

	client := lxc.NewContainerClient(conn, containerName)

	err = client.Create(aliasName)
	if err != nil {
		return err
	}

	err = client.Start()
	if err != nil {
		return err
	}

	addresses, err := client.WaitForNetworkReady()
	if err != nil {
		return err
	}

	slog.Info("Network is ready.", "addresses", addresses)

	command := []string{"bash", "-c", "printenv"}
	exitCode, stdout, stderr, err := client.ExecuteAsRoot(command, "/root")

	slog.Info("Execution result", "exitCode", exitCode, "stdout", stdout, "stderr", stderr)

	if err != nil {
		return err
	}

	err = client.Stop()
	if err != nil {
		return err
	}

	err = client.Delete()
	if err != nil {
		return err
	}

	return nil
}
