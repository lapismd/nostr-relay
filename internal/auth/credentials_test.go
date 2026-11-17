package auth

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRuntimeCredentialsRejectTraversalAndSupportsNamedSources(t *testing.T) {
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(directory+"/auth-key", []byte("key"), 0o600))
	store := RuntimeCredentials{SecretDir: directory, LookupEnv: func(name string) (string, bool) {
		return map[string]string{"AUTH_MASTER_KEY": "env-key"}[name], name == "AUTH_MASTER_KEY"
	}}
	value, err := store.Load("env:AUTH_MASTER_KEY")
	require.NoError(t, err)
	require.Equal(t, "env-key", string(value))
	value, err = store.Load("file:auth-key")
	require.NoError(t, err)
	require.Equal(t, "key", string(value))
	for _, invalid := range []string{"file:../key", "file:/tmp/key", "env:A-B", "literal:secret"} {
		_, err := store.Load(invalid)
		require.Error(t, err, invalid)
	}
}
