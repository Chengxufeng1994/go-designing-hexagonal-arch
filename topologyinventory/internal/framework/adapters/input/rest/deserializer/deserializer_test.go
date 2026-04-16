package deserializer

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLocationDeserializer(t *testing.T) {
	deserializer := NewLocationDeserializer()

	req := httptest.NewRequest(
		"POST",
		"/location",
		strings.NewReader(
			`{"address":"main","city":"taipei","state":"taiwan","zipCode":100,"country":"tw","latitude":25.04,"longitude":121.56}`,
		),
	)

	location, err := deserializer.Deserialize(req)
	if err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}

	if location.City != "taipei" {
		t.Fatalf("expected city taipei, got %q", location.City)
	}
}

func TestRouterDeserializer(t *testing.T) {
	deserializer := NewRouterDeserializer()

	req := httptest.NewRequest(
		"POST",
		"/router/",
		strings.NewReader(
			`{"id":{"uuid":"11111111-1111-1111-1111-111111111111"},"vendor":"CISCO","model":"XYZ0001","ip":{"ipAddress":"10.0.0.1"},"location":{"address":"main","city":"taipei","state":"taiwan","zipCode":100,"country":"tw","latitude":25.04,"longitude":121.56},"routerType":"EDGE","switches":{}}`,
		),
	)

	router, err := deserializer.Deserialize(req)
	if err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}

	if router.GetIP().Value() != "10.0.0.1" {
		t.Fatalf("expected ip 10.0.0.1, got %q", router.GetIP().Value())
	}
}

func TestSwitchDeserializer(t *testing.T) {
	deserializer := NewSwitchDeserializer()

	req := httptest.NewRequest(
		"POST",
		"/switch/create/id",
		strings.NewReader(
			`{"id":{"uuid":"22222222-2222-2222-2222-222222222222"},"routerId":{"uuid":"33333333-3333-3333-3333-333333333333"},"vendor":"CISCO","model":"XYZ0001","ip":{"ipAddress":"10.0.0.2"},"location":{"address":"main","city":"taipei","state":"taiwan","zipCode":100,"country":"tw","latitude":25.04,"longitude":121.56},"switchType":"LAYER 2","switchNetworks":[]}`,
		),
	)

	networkSwitch, err := deserializer.Deserialize(req)
	if err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}

	if networkSwitch.SwitchType.Value() != "LAYER 2" {
		t.Fatalf("expected switch type LAYER 2, got %q", networkSwitch.SwitchType.Value())
	}
}

func TestNetworkDeserializer(t *testing.T) {
	deserializer := NewNetworkDeserializer()

	req := httptest.NewRequest(
		"POST",
		"/network/add/id",
		strings.NewReader(`{"networkAddress":{"ipAddress":"10.0.1.0"},"networkName":"office","networkCidr":24}`),
	)

	network, err := deserializer.Deserialize(req)
	if err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}

	if network.NetworkCidr != 24 {
		t.Fatalf("expected cidr 24, got %d", network.NetworkCidr)
	}
}

func TestDeserializerRejectsInvalidJSON(t *testing.T) {
	deserializer := NewNetworkDeserializer()

	req := httptest.NewRequest(
		"POST",
		"/network/add/id",
		strings.NewReader(`{"networkAddress":`),
	)

	if _, err := deserializer.Deserialize(req); err == nil {
		t.Fatal("expected invalid json error")
	}
}
