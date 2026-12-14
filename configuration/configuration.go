//
//  (C) Copyright 2019 - 2025  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package configuration

import (
	"errors"
	"log"
	"os"

	"github.com/BurntSushi/toml"
)

// Configuration contains the HTTP server, logging, and rendering
// settings. Its TOML sections are named "server", "logging", and "rendering".
type Configuration struct {
	ServerConfiguration    ServerConfiguration    `toml:"server"`
	LoggingConfiguration   LoggingConfiguration   `toml:"logging"`
	RenderingConfiguration RenderingConfiguration `toml:"rendering"`
}

// ServerConfiguration contains the server's connection settings.
type ServerConfiguration struct {
	Address string `toml:"address"`
}

// LoggingConfiguration contains the application's logging settings.
type LoggingConfiguration struct {
	Debug bool `toml:"debug"`
}

// RenderingConfiguration contains the settings used to render fractal images.
type RenderingConfiguration struct {
	ImageFormat string `toml:"image_format"`
	BinaryPPM   bool   `toml:"binary_ppm"`
}

// LoadConfiguration reads and decodes a TOML configuration file.
//
// It returns an error if the file does not exist or cannot be read. If the
// TOML data is invalid, the current implementation logs the error and exits
// the process via log.Fatal.
func LoadConfiguration(configFileName string) (Configuration, error) {
	var configuration Configuration

	_, err := os.Stat(configFileName)

	if os.IsNotExist(err) {
		return configuration, errors.New("Config file does not exist.")
	}
	if err != nil {
		return configuration, err
	}

	_, err = toml.DecodeFile(configFileName, &configuration)
	if err != nil {
		log.Fatal(err)
		return configuration, err
	}
	return configuration, nil
}

// DefaultConfiguration returns the application's default server, logging, and
// rendering settings.
func DefaultConfiguration() Configuration {
	return Configuration{
		ServerConfiguration: ServerConfiguration{
			Address: ":8080",
		},
		LoggingConfiguration: LoggingConfiguration{
			Debug: true,
		},
		RenderingConfiguration: RenderingConfiguration{
			ImageFormat: "png",
			BinaryPPM:   false,
		},
	}
}
