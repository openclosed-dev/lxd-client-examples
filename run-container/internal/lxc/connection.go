package lxc

import (
	"log/slog"

	lxd "github.com/canonical/lxd/client"
)

func ConnectLocal() (lxd.InstanceServer, error) {

	slog.Info("Connecting to the local server...")

	conn, err := lxd.ConnectLXDUnix("", nil)
	if err != nil {
		return nil, err
	}

	slog.Info("Connected to the local server.")

	return conn, nil
}
