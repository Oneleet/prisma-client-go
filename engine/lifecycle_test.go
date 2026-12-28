package engine

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/steebchen/prisma-client-go/binaries"
)

const fakeEngineEnv = "PRISMA_CLIENT_GO_FAKE_ENGINE"

// TestMain lets the test binary stand in for the query engine, so these tests don't need a real one.
func TestMain(m *testing.M) {
	if os.Getenv(fakeEngineEnv) == "" {
		os.Exit(m.Run())
	}

	if os.Args[1] == "--version" {
		fmt.Println("query-engine " + binaries.EngineVersion)
		return
	}

	schema, err := os.ReadFile(os.Getenv("PRISMA_DML_PATH"))
	if err != nil || string(schema) != "test schema" {
		fmt.Fprintf(os.Stderr, `{"is_panic":false,"message":"unexpected schema %q"}`+"\n", schema)
		select {}
	}

	http.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"status":"ok"}`)
	})
	// os.Args is: <file> -p <port> --enable-raw-queries
	_ = http.ListenAndServe("localhost:"+os.Args[2], nil)
}

func TestConnect_removesSchemaTempFile(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)

	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("PRISMA_QUERY_ENGINE_BINARY", self)
	t.Setenv(fakeEngineEnv, "1")

	e := NewQueryEngine("test schema", false, "[]", "")
	require.NoError(t, e.Connect())

	files, err := filepath.Glob(filepath.Join(tmp, "schema-*.prisma"))
	require.NoError(t, err)
	assert.Empty(t, files)

	require.NoError(t, e.Disconnect())
}
