// Copyright © 2026 Robert Czechowski
// SPDX-License-Identifier: Apache-2.0

package hook

import (
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/gofrs/uuid"

	"github.com/ory/kratos/selfservice/flow/login"
	"github.com/ory/kratos/session"
	"github.com/ory/kratos/ui/node"
	"github.com/ory/x/httpx"
)

type (
	impossibleTravelDependencies interface {
		session.PersistenceProvider
	}
	ImpossibleTravel struct {
		r impossibleTravelDependencies
	}
)

type Location struct {
	Lat        float64
	Long       float64
	AccuracyKm float64
}

const MaxTravelSpeedKmH = 1000.0 // Based on max airliner speed

func NewImpossibleTravel(r impossibleTravelDependencies) *ImpossibleTravel {
	return &ImpossibleTravel{r: r}
}

const MeanEarthRadius = 6371.0

func getLocationForIpAddress(ipAddress string) Location {
	if strings.HasPrefix(ipAddress, "8") {
		// Return a location about 400 km away
		return Location{
			Lat:        51.3443,
			Long:       12.3769,
			AccuracyKm: 10.0,
		}
	}
	if strings.HasPrefix(ipAddress, "9") {
		// Return a location about 9300 km away
		return Location{
			Lat:        35.6793,
			Long:       139.7682,
			AccuracyKm: 10.0,
		}
	}

	// Return base location
	return Location{
		Lat:        50.9301,
		Long:       6.9544,
		AccuracyKm: 10.0,
	}
}

/* Calculate the distance in km for two Locations */
func MinDistanceKm(a, b Location) float64 {
	// Convert latitude and longitude coordinates to vectors on the unit sphere
	ax := math.Sin(math.Pi*(90.0-a.Lat)/180.0) * math.Sin(math.Pi*a.Long/180.0)
	ay := math.Sin(math.Pi*(90.0-a.Lat)/180.0) * math.Cos(math.Pi*a.Long/180.0)
	az := math.Cos(math.Pi * (90.0 - a.Lat) / 180.0)

	bx := math.Sin(math.Pi*(90.0-b.Lat)/180.0) * math.Sin(math.Pi*b.Long/180.0)
	by := math.Sin(math.Pi*(90.0-b.Lat)/180.0) * math.Cos(math.Pi*b.Long/180.0)
	bz := math.Cos(math.Pi * (90.0 - b.Lat) / 180.0)

	// Calculate angle between vectors in radians
	dot := ax*bx + ay*by + az*bz
	if dot > 1.0 {
		dot = 1.0
	}
	if dot < -1.0 {
		dot = -1.0
	}
	phi := math.Acos(dot)

	// Calculate distance and subtract accuracies of locations
	dist := MeanEarthRadius * phi
	return math.Max(0.0, dist-a.AccuracyKm-b.AccuracyKm)
}

func (it *ImpossibleTravel) ExecuteLoginPostHook(_ http.ResponseWriter, r *http.Request, _ node.UiNodeGroup, _ *login.Flow, s *session.Session) error {
	currentLocation := getLocationForIpAddress(httpx.ClientIP(r))
	currentTime := time.Now().UTC()

	sessions, _, err := it.r.SessionPersister().ListSessionsByIdentity(r.Context(), s.IdentityID, nil, 1, 10, uuid.Nil, session.ExpandEverything)
	if err != nil {
		return err
	}

	if len(sessions) == 0 {
		return nil
	}

	for _, sess := range sessions {
		for _, device := range sess.Devices {
			beforeLocation := getLocationForIpAddress(*device.IPAddress)
			beforeTime := device.CreatedAt

			minDistKm := MinDistanceKm(currentLocation, beforeLocation)
			duration := currentTime.Sub(beforeTime)
			durationHs := math.Max(0.0, duration.Hours())

			minAttemptedLoginSpeedKmH := minDistKm / durationHs

			if minAttemptedLoginSpeedKmH > MaxTravelSpeedKmH {
				return login.ErrImpossibleTravel()
			}
		}
	}

	return nil
}
