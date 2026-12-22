package handler

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/guitaramust-sudo/Avitosha/app/backend/internal/rpc"
	"github.com/guitaramust-sudo/Avitosha/app/backend/internal/usecase"
)

func TestMarketplaceEventIDConflict(t *testing.T) {
	t.Parallel()

	conflict := usecase.ErrEventIDConflict
	for name, err := range map[string]error{
		"direct":  conflict,
		"wrapped": fmt.Errorf("add favorite: %w", conflict),
		"rpc":     rpc.DecodeGameError(rpc.GameError(conflict)),
	} {
		t.Run(name, func(t *testing.T) {
			status, code, _ := mapMarketplaceError(err)
			if status != http.StatusConflict || code != "event_id_conflict" {
				t.Fatalf("got (%d, %q), want (409, event_id_conflict)", status, code)
			}
		})
	}
}
