// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package navigation_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/octobud-hq/octobud/backend/internal/api/navigation"
	"github.com/octobud-hq/octobud/backend/internal/tray"
)

// The tray can't import this package, so it declares the port and the
// broadcaster satisfies it structurally.
var _ tray.Navigator = (*navigation.Broadcaster)(nil)

func TestBroadcastReachesSubscribers(t *testing.T) {
	b := navigation.NewBroadcaster(zap.NewNop())
	ch := b.Subscribe()
	defer b.Unsubscribe(ch)

	var navigator tray.Navigator = b
	navigator.Broadcast(context.Background(), "/views/starred")

	select {
	case event := <-ch:
		require.Equal(t, "/views/starred", event.URL)
	case <-time.After(time.Second):
		t.Fatal("no navigation event")
	}
}
