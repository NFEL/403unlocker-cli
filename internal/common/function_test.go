package common

import "testing"

func TestConfigURLFromEnv(t *testing.T) {
	const (
		envName  = "UNLOCKER_TEST_CONFIG_URL"
		fallback = "https://example.com/default.yml"
		override = "https://mirror.example.com/config.yml"
	)

	t.Run("uses fallback when environment variable is unset", func(t *testing.T) {
		t.Setenv(envName, "")
		if got := configURLFromEnv(envName, fallback); got != fallback {
			t.Fatalf("configURLFromEnv() = %q, want %q", got, fallback)
		}
	})

	t.Run("uses environment override", func(t *testing.T) {
		t.Setenv(envName, override)
		if got := configURLFromEnv(envName, fallback); got != override {
			t.Fatalf("configURLFromEnv() = %q, want %q", got, override)
		}
	})
}
