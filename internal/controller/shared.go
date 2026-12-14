package controller

import (
	"chronosphere.io/chronosphere-operator/chronosphere_client"
	"github.com/go-openapi/errors"
	httptransport "github.com/go-openapi/runtime/client"
	"maps"
	"net/http"
	"os"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"slices"
)

// ignoreStatusWrites drops updates that change only the status. A failed
// reconcile writes its error there, and an error that differs on every
// attempt would otherwise retry in a tight loop instead of backing off.
// This relies on a reconcile that applies a change returning an error when it
// cannot save the status.
var ignoreStatusWrites = builder.WithPredicates(predicate.Funcs{UpdateFunc: reconcileOnUpdate})

func reconcileOnUpdate(e event.UpdateEvent) bool {
	before, after := e.ObjectOld, e.ObjectNew
	return before.GetResourceVersion() == after.GetResourceVersion() ||
		before.GetGeneration() != after.GetGeneration() ||
		before.GetDeletionTimestamp().IsZero() != after.GetDeletionTimestamp().IsZero() ||
		!slices.Equal(before.GetFinalizers(), after.GetFinalizers()) ||
		!maps.Equal(before.GetLabels(), after.GetLabels()) ||
		!maps.Equal(before.GetAnnotations(), after.GetAnnotations())
}

func GetChronosphereClient() (chronosphere_client.ChronosphereClient, error) {
	gatewayAddress := os.Getenv("GATEWAY_ADDRESS")
	if gatewayAddress == "" {
		return chronosphere_client.ChronosphereClient{}, errors.New(500, "GATEWAY_ADDRESS is not set")
	}
	apiToken := os.Getenv("API_TOKEN")
	if apiToken == "" {
		return chronosphere_client.ChronosphereClient{}, errors.New(500, "API_TOKEN is not set")
	}
	customTransport := httptransport.New(gatewayAddress, chronosphere_client.DefaultBasePath, chronosphere_client.DefaultSchemes)
	customTransport.Transport = &CustomTransport{
		rt: http.DefaultTransport,
	}
	customTransport.DefaultAuthentication = httptransport.BearerToken(apiToken)
	client := chronosphere_client.New(customTransport, nil)
	return *client, nil
}

type CustomTransport struct {
	rt http.RoundTripper
}

func (c *CustomTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	uiLockResources := os.Getenv("UI_LOCK_RESOURCES")
	if uiLockResources == "true" {
		req.Header.Set("User-Agent", "chrono-config-k8s-operator/v0.43.0-a1dab007")
	}
	return c.rt.RoundTrip(req)
}
