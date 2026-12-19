package hortifruti_test

import (
	"testing"

	"github.com/voska/hortifruti"
	"github.com/voska/vtexkit/store"
)

func TestDeliveryWindowsUseBrasiliaTime(t *testing.T) {
	if !hortifruti.Store.Quirks.Has(store.DeliveryWindowsBRT) {
		t.Error("zero-offset delivery windows already contain Brasília hours")
	}
}
