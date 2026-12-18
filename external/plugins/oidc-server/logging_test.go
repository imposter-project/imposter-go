package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
	"github.com/imposter-project/imposter-go/external/shared"
	"gopkg.in/yaml.v3"
)

func TestOIDCServerConfigureDoesNotLogSecrets(t *testing.T) {
	t.Run("HMAC configuration", func(t *testing.T) {
		const (
			password     = "user-password-do-not-log-158"
			clientSecret = "client-secret-do-not-log-158"
			hmacSecret   = "hmac-secret-do-not-log-158-0123456789"
		)

		config := &OIDCConfig{
			PathPrefix: defaultPathPrefix,
			Users: []User{
				{Username: "logging-user", Password: password},
			},
			Clients: []Client{
				{
					ClientID:     "logging-client",
					ClientSecret: clientSecret,
					RedirectURIs: []string{"https://example.com/callback"},
				},
			},
			JWTConfig: &JWTConfig{Algorithm: "HS256", Secret: hmacSecret},
		}

		assertSecretsAbsentFromConfigurationLogs(t, config, password, clientSecret, hmacSecret)
	})

	t.Run("RSA configuration", func(t *testing.T) {
		const (
			password     = "rsa-user-password-do-not-log-158"
			clientSecret = "rsa-client-secret-do-not-log-158"
		)

		privateKeyPEM, publicKeyPEM, keyID, err := generateRSAKeyPair()
		if err != nil {
			t.Fatalf("failed to generate RSA key pair: %v", err)
		}

		config := &OIDCConfig{
			PathPrefix: defaultPathPrefix,
			Users: []User{
				{Username: "rsa-logging-user", Password: password},
			},
			Clients: []Client{
				{
					ClientID:     "rsa-logging-client",
					ClientSecret: clientSecret,
					RedirectURIs: []string{"https://example.com/callback"},
				},
			},
			JWTConfig: &JWTConfig{
				Algorithm:     "RS256",
				PrivateKeyPEM: privateKeyPEM,
				PublicKeyPEM:  publicKeyPEM,
				KeyID:         keyID,
			},
		}

		assertSecretsAbsentFromConfigurationLogs(t, config, password, clientSecret, privateKeyPEM)
	})
}

func assertSecretsAbsentFromConfigurationLogs(t *testing.T, config *OIDCConfig, sensitiveValues ...string) {
	t.Helper()

	pluginConfig, err := yaml.Marshal(config)
	if err != nil {
		t.Fatalf("failed to marshal plugin configuration: %v", err)
	}

	var logBuffer bytes.Buffer
	server := &OIDCServer{
		logger: hclog.New(&hclog.LoggerOptions{
			Level:      hclog.Trace,
			Output:     &logBuffer,
			JSONFormat: true,
		}),
	}

	_, err = server.Configure(shared.ExternalConfig{
		Server: shared.ServerConfig{URL: "https://example.com"},
		Configs: []shared.LightweightConfig{
			{PluginConfig: pluginConfig},
		},
	})
	if err != nil {
		t.Fatalf("failed to configure OIDC server: %v", err)
	}

	logOutput := logBuffer.String()
	if logOutput == "" {
		t.Fatal("expected configuration logs to be written")
	}
	if !strings.Contains(logOutput, `"users":1`) || !strings.Contains(logOutput, `"clients":1`) {
		t.Error("expected configuration summary to contain user and client counts")
	}

	for index, value := range sensitiveValues {
		encodings := map[string]string{
			"raw value":     value,
			"base64 value":  base64.StdEncoding.EncodeToString([]byte(value)),
			"decimal bytes": fmt.Sprint([]byte(value)),
		}
		for description, encodedValue := range encodings {
			if strings.Contains(logOutput, encodedValue) {
				t.Errorf("configuration logs contain sensitive value %d as %s", index, description)
			}
		}
	}

	rawConfigEncodings := map[string]string{
		"raw configuration":         string(pluginConfig),
		"base64 raw configuration":  base64.StdEncoding.EncodeToString(pluginConfig),
		"decimal raw configuration": fmt.Sprint(pluginConfig),
	}
	for description, encodedValue := range rawConfigEncodings {
		if strings.Contains(logOutput, encodedValue) {
			t.Errorf("configuration logs contain %s", description)
		}
	}
}
