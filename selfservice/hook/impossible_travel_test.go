// Copyright © 2026 Robert Czechowski
// SPDX-License-Identifier: Apache-2.0

package hook_test

import (
	"context"
	"math"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ory/kratos/identity"
	"github.com/ory/kratos/pkg"
	"github.com/ory/kratos/pkg/testhelpers"
	"github.com/ory/kratos/selfservice/flow/login"
	"github.com/ory/kratos/selfservice/hook"
	"github.com/ory/kratos/session"
	"github.com/ory/kratos/ui/node"
	"github.com/ory/kratos/x"
)

func TestImpossibleTravelPossible(t *testing.T) {
	conf, reg := pkg.NewFastRegistryWithMocks(t)
	testhelpers.SetDefaultIdentitySchema(conf, "file://./stub/code.schema.json")
	h := hook.NewImpossibleTravel(reg)

	t.Run("accept login when traveling at possible speed", func(t *testing.T) {
		testIdentity := identity.NewIdentity(conf.DefaultIdentityTraitsSchemaID(context.Background()))
		require.NoError(t, reg.PrivilegedIdentityPool().CreateIdentity(context.Background(), testIdentity))

		// Old session from one location
		ipStr := "7.7.7.7"
		oldSession := &session.Session{
			ID:              x.NewUUID(),
			IdentityID:      testIdentity.ID,
			Active:          true,
			AuthenticatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago
			ExpiresAt:       time.Now().Add(1 * time.Hour),
			Devices: []session.Device{
				{
					ID:        x.NewUUID(),
					IPAddress: &ipStr,
					UpdatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago,
					CreatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago,
				},
			},
		}
		require.NoError(t, reg.SessionPersister().UpsertSession(context.Background(), oldSession))

		// Simulate login from other location
		r := httptest.NewRequest("POST", "/self-service/login", nil)
		r.RemoteAddr = "8.8.8.8:1234"

		f := &login.Flow{ID: x.NewUUID()}
		s := &session.Session{
			ID:         x.NewUUID(),
			IdentityID: testIdentity.ID,
			Active:     true,
		}

		// Execute the hook and assert it catches the violation
		err := h.ExecuteLoginPostHook(httptest.NewRecorder(), r, node.DefaultGroup, f, s)
		assert.NoError(t, err, "Should not fail because time delta between different IPs is long enough")
	})
}

func TestImpossibleTravelImpossible(t *testing.T) {
	conf, reg := pkg.NewFastRegistryWithMocks(t)
	testhelpers.SetDefaultIdentitySchema(conf, "file://./stub/code.schema.json")
	h := hook.NewImpossibleTravel(reg)

	t.Run("rejects login when traveling impossibly fast", func(t *testing.T) {
		testIdentity := identity.NewIdentity(conf.DefaultIdentityTraitsSchemaID(context.Background()))
		require.NoError(t, reg.PrivilegedIdentityPool().CreateIdentity(context.Background(), testIdentity))

		// Old session from one location
		ipStr := "7.7.7.7"
		oldSession := &session.Session{
			ID:              x.NewUUID(),
			IdentityID:      testIdentity.ID,
			Active:          true,
			AuthenticatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago,
			ExpiresAt:       time.Now().Add(1 * time.Hour),
			Devices: []session.Device{
				{
					ID:        x.NewUUID(),
					IPAddress: &ipStr,
					UpdatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago,
					CreatedAt: time.Now().Add(-1 * time.Hour), // 1 hour ago,
				},
			},
		}
		require.NoError(t, reg.SessionPersister().UpsertSession(context.Background(), oldSession))

		// Simulate login from other location
		r := httptest.NewRequest("POST", "/self-service/login", nil)
		r.RemoteAddr = "9.9.9.9:1234"

		f := &login.Flow{ID: x.NewUUID()}
		s := &session.Session{
			ID:         x.NewUUID(),
			IdentityID: testIdentity.ID,
			Active:     true,
		}

		// Execute the hook and assert it catches the violation
		err := h.ExecuteLoginPostHook(httptest.NewRecorder(), r, node.DefaultGroup, f, s)
		assert.Error(t, err, "Should fail because time delta between different IPs is too short")
	})
}

func TestMinDistanceKm(t *testing.T) {
	t.Run("The same location is 0 km apart", func(t *testing.T) {
		locationA := hook.Location{
			Lat:        50.9301,
			Long:       6.9544,
			AccuracyKm: 10.0,
		}

		assert.Equal(t, 0.0, hook.MinDistanceKm(locationA, locationA))
	})

	t.Run("The antipodes are about 20.000 km apart", func(t *testing.T) {
		locationA := hook.Location{
			Lat:        50.9301,
			Long:       6.9544,
			AccuracyKm: 10.0,
		}

		locationB := hook.Location{
			Lat:        -50.9301,
			Long:       186.9544,
			AccuracyKm: 10.0,
		}

		assert.InDelta(t, math.Pi, 22/7.0, 0.01)
		assert.InDelta(t, 20000.0, hook.MinDistanceKm(locationA, locationB), 20)
	})
}
