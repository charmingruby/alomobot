package pokeapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetPokemon(t *testing.T) {
	status := http.StatusOK
	body := `{"id":1,"name":"bulbasaur","types":[{"slot":1,"type":{"name":"grass"}},{"slot":2,"type":{"name":"poison"}}]}`

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/pokemon/1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := server.Client()
	transport := client.Transport.(*http.Transport)
	transport.TLSClientConfig.ServerName = server.Certificate().DNSNames[0]
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}

	api := &PokeAPI{client: client}

	t.Run("success", func(t *testing.T) {
		pokemon, err := api.GetPokemon(t.Context(), " 1 ")
		if err != nil {
			t.Fatal(err)
		}

		if pokemon.ID != 1 || pokemon.Name != "bulbasaur" || pokemon.PrimaryType != "grass" ||
			pokemon.SecondaryType == nil || *pokemon.SecondaryType != "poison" {
			t.Fatalf("unexpected pokemon: %+v", pokemon)
		}
	})

	t.Run("not found", func(t *testing.T) {
		status = http.StatusNotFound

		_, err := api.GetPokemon(t.Context(), "1")
		if !errors.Is(err, ErrPokemonNotFound) {
			t.Fatalf("got %v, want ErrPokemonNotFound", err)
		}
	})

	t.Run("server error", func(t *testing.T) {
		status = http.StatusInternalServerError

		_, err := api.GetPokemon(t.Context(), "1")
		if err == nil || errors.Is(err, ErrPokemonNotFound) {
			t.Fatalf("server failure misclassified: %v", err)
		}
	})

	t.Run("invalid response", func(t *testing.T) {
		status = http.StatusOK
		body = "{"

		_, err := api.GetPokemon(t.Context(), "1")
		if err == nil || errors.Is(err, ErrPokemonNotFound) {
			t.Fatalf("decode failure misclassified: %v", err)
		}
	})

	t.Run("cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := api.GetPokemon(ctx, "1")
		if !errors.Is(err, context.Canceled) || errors.Is(err, ErrPokemonNotFound) {
			t.Fatalf("cancellation misclassified: %v", err)
		}
	})

	server.Close()

	t.Run("network error", func(t *testing.T) {
		_, err := api.GetPokemon(t.Context(), "1")
		if err == nil || errors.Is(err, ErrPokemonNotFound) {
			t.Fatalf("network failure misclassified: %v", err)
		}
	})
}
