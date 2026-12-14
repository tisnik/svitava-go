//
//  (C) Copyright 2026  Pavel Tisnovsky
//
//  All rights reserved. This program and the accompanying materials
//  are made available under the terms of the Eclipse Public License v1.0
//  which accompanies this distribution, and is available at
//  http://www.eclipse.org/legal/epl-v10.html
//
//  Contributors:
//      Pavel Tisnovsky
//

package configuration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/tisnik/svitava-go/configuration"
)

func TestLoadConfiguration(t *testing.T) {
	t.Run("loads valid TOML", func(t *testing.T) {
		configPath := filepath.Join(t.TempDir(), "config.toml")
		content := `
[server]
address = "127.0.0.1:8080"

[logging]
debug = true

[rendering]
image_format = "png"
binary_ppm = false
`
		if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		loadedConfiguration, err := configuration.LoadConfiguration(configPath)
		if err != nil {
			t.Fatalf("LoadConfiguration() error = %v", err)
		}

		if loadedConfiguration.ServerConfiguration.Address != "127.0.0.1:8080" {
			t.Errorf("server address = %q, want %q",
				loadedConfiguration.ServerConfiguration.Address,
				"127.0.0.1:8080")
		}
		if !loadedConfiguration.LoggingConfiguration.Debug {
			t.Error("logging debug = false, want true")
		}
		if loadedConfiguration.RenderingConfiguration.ImageFormat != "png" {
			t.Errorf("image format = %q, want %q",
				loadedConfiguration.RenderingConfiguration.ImageFormat,
				"png")
		}
		if loadedConfiguration.RenderingConfiguration.BinaryPPM {
			t.Error("binary_ppm = true, want false")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		configPath := filepath.Join(t.TempDir(), "missing.toml")

		loadedConfiguration, err := configuration.LoadConfiguration(configPath)
		if err == nil {
			t.Fatal("LoadConfiguration() error = nil, want an error")
		}
		if err.Error() != "Config file does not exist." {
			t.Errorf("error = %q, want %q",
				err.Error(),
				"Config file does not exist.")
		}
		if loadedConfiguration != (configuration.Configuration{}) {
			t.Errorf("configuration = %#v, want zero value",
				loadedConfiguration)
		}
	})
}

// LoadConfiguration calls log.Fatal for malformed TOML, which exits the process.
// Run it in a subprocess so that behavior can be tested without terminating the
// main test process.
func TestLoadConfigurationMalformedTOML(t *testing.T) {
	if os.Getenv("CONFIGURATION_TEST_HELPER") == "1" {
		_, _ = configuration.LoadConfiguration(os.Getenv("CONFIGURATION_TEST_FILE"))
		return
	}

	configPath := filepath.Join(t.TempDir(), "invalid.toml")
	if err := os.WriteFile(configPath, []byte("[server\naddress ="), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestLoadConfigurationMalformedTOML$")
	cmd.Env = append(os.Environ(),
		"CONFIGURATION_TEST_HELPER=1",
		"CONFIGURATION_TEST_FILE="+configPath,
	)
	if err := cmd.Run(); err == nil {
		t.Fatal("expected subprocess to exit unsuccessfully for malformed TOML")
	}
}

func TestDefaultConfiguration(t *testing.T) {
	loadedConfiguration := configuration.DefaultConfiguration()

	if loadedConfiguration.ServerConfiguration.Address != ":8080" {
		t.Errorf("ServerConfiguration.Address = %q, want %q",
			loadedConfiguration.ServerConfiguration.Address,
			":8080")
	}

	if loadedConfiguration.LoggingConfiguration.Debug != true {
		t.Errorf("LoggingConfiguration.Debug = %t, want true",
			loadedConfiguration.LoggingConfiguration.Debug)
	}

	if loadedConfiguration.RenderingConfiguration.ImageFormat != "png" {
		t.Errorf("RenderingConfiguration.ImageFormat = %q, want %q",
			loadedConfiguration.RenderingConfiguration.ImageFormat,
			"png")
	}

	if loadedConfiguration.RenderingConfiguration.BinaryPPM != false {
		t.Errorf("RenderingConfiguration.BinaryPPM = %t, want false",
			loadedConfiguration.RenderingConfiguration.BinaryPPM)
	}
}
