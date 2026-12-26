package redis

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDurationOptions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		socket, backoff any
	}{
		{"numeric", 1500, 1500000000},
		{"string", "1.5s", "1500ms"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := newOptionsFromObject(map[string]any{
				"socket":          map[string]any{"dialTimeout": tc.socket, "idleTimeout": tc.socket},
				"minRetryBackoff": tc.backoff,
			})
			require.NoError(t, err)
			require.Equal(t, 1500*time.Millisecond, opts.DialTimeout)
			require.Equal(t, opts.DialTimeout, opts.ConnMaxIdleTime)
			require.Equal(t, opts.DialTimeout, opts.MinRetryBackoff)
		})
	}

	_, err := newOptionsFromObject(map[string]any{"socket": map[string]any{"readTimeout": "soon"}})
	require.Error(t, err)
}

func TestDurationOptionEdges(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name            string
		value           any
		socket, backoff time.Duration
	}{
		{"null", nil, 0, 0},
		{"zero", 0, 0, 0},
		{"negative numeric", -1, -time.Millisecond, -time.Nanosecond},
		{"negative string", "-1ms", -time.Millisecond, -time.Millisecond},
		{"fractional string", "0.5ms", 500 * time.Microsecond, 500 * time.Microsecond},
		{"compound day", "1d2h", 26 * time.Hour, 26 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts, err := newOptionsFromObject(map[string]any{
				"masterName":      "primary",
				"socket":          map[string]any{"writeTimeout": tc.value, "poolTimeout": tc.value, "maxConnAge": tc.value},
				"maxRetryBackoff": tc.value,
			})
			require.NoError(t, err)
			require.Equal(t, tc.socket, opts.WriteTimeout)
			require.Equal(t, tc.socket, opts.PoolTimeout)
			require.Equal(t, tc.socket, opts.ConnMaxLifetime)
			require.Equal(t, tc.backoff, opts.MaxRetryBackoff)
		})
	}

	for _, value := range []any{"", "soon", "1fortnight", true, 1.5, []any{1}, map[string]any{}} {
		_, err := newOptionsFromObject(map[string]any{"socket": map[string]any{"readTimeout": value}})
		require.Errorf(t, err, "socket input %#v", value)
		_, err = newOptionsFromObject(map[string]any{"socket": map[string]any{}, "minRetryBackoff": value})
		require.Errorf(t, err, "backoff input %#v", value)
	}
}

func TestClusterDurationOptions(t *testing.T) {
	t.Parallel()
	node := func(host string, timeout any) map[string]any {
		return map[string]any{"socket": map[string]any{"host": host, "port": 6379, "readTimeout": timeout}}
	}
	parse := func(second any) error {
		_, err := newOptionsFromObject(map[string]any{"cluster": map[string]any{
			"nodes": []any{node("first", 1000), node("second", second)},
		}})
		return err
	}
	require.NoError(t, parse("1s"))
	require.ErrorContains(t, parse("2s"), "inconsistent readTimeout")
}
