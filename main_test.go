package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func newTestServer(t *testing.T) (*httptest.Server, *Store) {
	t.Helper()
	dir := t.TempDir()
	s, err := NewStore(filepath.Join(dir, "chain.json"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return httptest.NewServer(newMux(s)), s
}

func postJSON(t *testing.T, url string, body string) *http.Response {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func TestChainSeedsAndLinks(t *testing.T) {
	c := NewChain()
	if len(c.Blocks) != 3 {
		t.Fatalf("want 3 blocks (genesis + 2 seeds), got %d", len(c.Blocks))
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("fresh chain should be valid: %v", err)
	}
	ships := c.Shipments()
	if len(ships) != 2 || ships[0].ID != "shipment-001" || ships[1].ID != "shipment-002" {
		t.Fatalf("want the 2 seed shipments, got %+v", ships)
	}
}

func TestChainTamperDetected(t *testing.T) {
	c := NewChain()
	c.Blocks[1].Shipment.QuantityKg = 9999
	if err := c.Validate(); err == nil {
		t.Fatal("changing an old block should break validation")
	}
}

func TestAddShipmentAndPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	sh := Shipment{ID: "shipment-003", FarmerName: "Yirgacheffe Co-op", ExporterName: "Sidama Export",
		Destination: "Hamburg", CropType: "Coffee", QuantityKg: 300, ValueUSD: 1500,
		Status: "CREATED", BankApprovalState: "PENDING"}
	if _, err := s.AddShipment(sh); err != nil {
		t.Fatalf("AddShipment: %v", err)
	}
	if _, err := s.AddShipment(sh); err != errDuplicate {
		t.Fatalf("adding the same shipment twice should be a duplicate error, got %v", err)
	}
	s2, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Chain().Blocks) != 4 {
		t.Fatalf("want 4 blocks after reload, got %d", len(s2.Chain().Blocks))
	}
	if err := s2.Chain().Validate(); err != nil {
		t.Fatalf("reloaded chain should be valid: %v", err)
	}
}

func TestAPIListGetAndCreate(t *testing.T) {
	srv, _ := newTestServer(t)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/shipments")
	if err != nil {
		t.Fatal(err)
	}
	var ships []Shipment
	if err := json.NewDecoder(resp.Body).Decode(&ships); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(ships) != 2 {
		t.Fatalf("want 2 seed shipments, got %d", len(ships))
	}

	resp = postJSON(t, srv.URL+"/api/shipments", `{"id":"shipment-003","farmerName":"Yirgacheffe Co-op","exporterName":"Sidama Export","destination":"Hamburg","cropType":"Coffee","quantityKg":300,"valueUSD":1500}`)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("want 201, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = http.Get(srv.URL + "/api/shipments/shipment-003")
	if err != nil {
		t.Fatal(err)
	}
	var one Shipment
	_ = json.NewDecoder(resp.Body).Decode(&one)
	resp.Body.Close()
	if one.FarmerName != "Yirgacheffe Co-op" || one.Status != "CREATED" {
		t.Fatalf("unexpected shipment: %+v", one)
	}
}

func TestAPIValidationAnd404(t *testing.T) {
	srv, _ := newTestServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL+"/api/shipments", `{"id":"x","farmerName":""}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("missing farmer name should be 400, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = postJSON(t, srv.URL+"/api/shipments", `{not json`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad json should be 400, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err := http.Get(srv.URL + "/api/shipments/nope")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("missing shipment should be 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestAPIApproveReject(t *testing.T) {
	srv, s := newTestServer(t)
	defer srv.Close()

	resp := postJSON(t, srv.URL+"/api/shipments/shipment-001/approve", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("approve should be 200, got %d", resp.StatusCode)
	}
	var sh Shipment
	_ = json.NewDecoder(resp.Body).Decode(&sh)
	resp.Body.Close()
	if sh.BankApprovalState != "APPROVED" || sh.Status != "BANK_APPROVED" {
		t.Fatalf("unexpected approved shipment: %+v", sh)
	}
	if len(s.Chain().Blocks) != 4 {
		t.Fatalf("approve should add a block, chain has %d blocks", len(s.Chain().Blocks))
	}
	if err := s.Chain().Validate(); err != nil {
		t.Fatalf("chain should still be valid after approve: %v", err)
	}

	resp = postJSON(t, srv.URL+"/api/shipments/shipment-002/reject", "")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reject should be 200, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp = postJSON(t, srv.URL+"/api/shipments/nope/approve", "")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("approving a missing shipment should be 404, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestAPIChainValidate(t *testing.T) {
	srv, _ := newTestServer(t)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/chain/validate")
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out["valid"] != true {
		t.Fatalf("chain should validate, got %+v", out)
	}

	resp, err = http.Get(srv.URL + "/chain")
	if err != nil {
		t.Fatal(err)
	}
	var blocks []Block
	_ = json.NewDecoder(resp.Body).Decode(&blocks)
	resp.Body.Close()
	if len(blocks) != 3 {
		t.Fatalf("want 3 blocks, got %d", len(blocks))
	}
	if blocks[1].PrevHash != blocks[0].Hash {
		t.Fatal("blocks should be linked by hash")
	}
}

func TestHealth(t *testing.T) {
	srv, _ := newTestServer(t)
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}
}
