package connector

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"maunium.net/go/mautrix/bridgev2"
)

func TestGroupEventHandled(t *testing.T) {
	jid := types.NewJID("123456789-123", types.GroupServer)
	ctx := context.Background()
	cases := []struct {
		name string
		res  bridgev2.EventHandlingResult
		want bool
	}{
		{"success", bridgev2.EventHandlingResultSuccess, true},
		{"not in group", bridgev2.EventHandlingResultFailed.WithError(whatsmeow.ErrNotInGroup), true},
		{"not in group wrapped", bridgev2.EventHandlingResultFailed.WithError(fmt.Errorf("get group info: %w", whatsmeow.ErrNotInGroup)), true},
		{"group not found", bridgev2.EventHandlingResultFailed.WithError(whatsmeow.ErrGroupNotFound), true},
		{"other error", bridgev2.EventHandlingResultFailed.WithError(errors.New("database is locked")), false},
		{"failed without error", bridgev2.EventHandlingResultFailed, false},
	}
	for _, c := range cases {
		if got := groupEventHandled(ctx, jid, c.res); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
