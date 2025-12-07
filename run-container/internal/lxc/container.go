package lxc

import (
	"bytes"
	"io"
	"log/slog"
	"strings"
	"time"

	lxd "github.com/canonical/lxd/client"
	"github.com/canonical/lxd/shared/api"
)

type ContainerClient struct {
	conn lxd.InstanceServer
	name string
}

func NewContainerClient(conn lxd.InstanceServer, name string) ContainerClient {
	return ContainerClient{
		conn,
		name,
	}
}

func (client ContainerClient) Create(aliasName string) error {

	request := api.InstancesPost{
		Type: "container",
		Name: client.name,
		Source: api.InstanceSource{
			Type:  "image",
			Alias: aliasName,
		},
	}

	slog.Info("Creating container instance...", "image", aliasName, "name", client.name)

	op, err := client.conn.CreateInstance(request)
	if err != nil {
		return err
	}

	err = op.Wait()
	if err != nil {
		return err
	}

	slog.Info("Created container instance.", "name", client.name)

	return nil
}

func (client ContainerClient) Delete() error {

	slog.Info("Deleting container instance...", "name", client.name)

	op, err := client.conn.DeleteInstance(client.name)

	if err != nil {
		return err
	}

	err = op.Wait()
	if err != nil {
		return err
	}

	slog.Info("Deleted container instance.", "name", client.name)

	return nil
}

func (client ContainerClient) Start() error {

	slog.Info("Starting container instance...", "name", client.name)

	err := client.update("start")
	if err != nil {
		return err
	}

	slog.Info("Started container instance.", "name", client.name)

	return nil
}

func (client ContainerClient) Stop() error {

	slog.Info("Stopping container instance...", "name", client.name)

	err := client.update("stop")
	if err != nil {
		return err
	}

	slog.Info("Stopped container instance.", "name", client.name)

	return nil
}

func (client ContainerClient) GetState() (*api.InstanceState, error) {

	state, _, err := client.conn.GetInstanceState(client.name)
	if err != nil {
		return nil, err
	}

	return state, nil
}

func (client ContainerClient) GetInetAddresses() ([]string, error) {

	var addresses []string

	state, err := client.GetState()
	if err != nil {
		return nil, err
	}

	for key, value := range state.Network {
		if key == "lo" {
			continue
		}
		for _, address := range value.Addresses {
			if address.Family == "inet" {
				addresses = append(addresses, address.Address)
			}
		}
	}

	return addresses, nil
}

func (client ContainerClient) WaitForNetworkReady() ([]string, error) {

	for {
		slog.Info("Waiting for network ready...")

		addresses, err := client.GetInetAddresses()
		if err != nil {
			return nil, err
		}

		if len(addresses) > 0 {
			return addresses, nil
		}

		time.Sleep(2 * time.Second)
	}
}

func (client ContainerClient) ExecuteAsRoot(command []string, workDir string) (int, string, string, error) {

	request := api.InstanceExecPost{
		Command:     command,
		WaitForWS:   true,
		Interactive: false,
		User:        0,
		Group:       0,
		Cwd:         workDir,
	}

	var stdout strings.Builder
	var stderr strings.Builder

	args := lxd.InstanceExecArgs{
		Stdin:    bytes.NewReader(nil), // disable stdin
		Stdout:   io.Writer(&stdout),
		Stderr:   io.Writer(&stderr),
		DataDone: make(chan bool),
	}

	slog.Info("Executing command...", "command", command)

	op, err := client.conn.ExecInstance(client.name, request, &args)
	if err != nil {
		return -1, "", "", err
	}

	err = op.Wait()
	exitCode, _ := getExitCode(op)

	// Wait for I/O completion
	<-args.DataDone

	slog.Info("Executed command")

	return exitCode, stdout.String(), stderr.String(), err
}

func (client ContainerClient) update(action string) error {

	request := api.InstanceStatePut{
		Action:  action,
		Timeout: -1,
	}

	op, err := client.conn.UpdateInstanceState(client.name, request, "")
	if err != nil {
		return err
	}

	err = op.Wait()
	if err != nil {
		return err
	}

	return nil
}

func getExitCode(op lxd.Operation) (int, bool) {

	apiOp := op.Get()
	if apiOp.Metadata != nil {
		returnCode, ok := apiOp.Metadata["return"].(float64)
		if ok {
			return int(returnCode), true
		}
	}

	return -1, false
}
