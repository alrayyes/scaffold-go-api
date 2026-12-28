package config_test

import (
	"testing"

	"github.com/alrayyes/scaffold-go-api/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	t.Parallel()

	for _, addr := range []string{":8080", "127.0.0.1:0", "localhost:http", "[::1]:65535"} {
		t.Run("accepts "+addr, func(t *testing.T) {
			t.Parallel()
			assert.NoError(t, config.Config{Addr: addr}.Validate())
		})
	}

	for _, addr := range []string{"", "8080", "localhost:", ":65536", ":nope"} {
		t.Run("rejects "+addr, func(t *testing.T) {
			t.Parallel()
			assert.ErrorContains(t, config.Config{Addr: addr}.Validate(), "ADDR")
		})
	}
}
