package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Shipment is one coffee or tea shipment, from a farmer to a buyer abroad.
type Shipment struct {
	ID                string  `json:"id"`
	FarmerName        string  `json:"farmerName"`
	ExporterName      string  `json:"exporterName"`
	Destination       string  `json:"destination"`
	CropType          string  `json:"cropType"`
	QuantityKg        int     `json:"quantityKg"`
	ValueUSD          float64 `json:"valueUSD"`
	Status            string  `json:"status"`
	BankApprovalState string  `json:"bankApprovalState"`
}

// Block is one entry in the chain. Every block holds one shipment and
// the hash of the block before it, so you cannot change an old entry
// without breaking every block after it.
type Block struct {
	Index     int       `json:"index"`
	Timestamp time.Time `json:"timestamp"`
	Shipment  Shipment  `json:"shipment"`
	PrevHash  string    `json:"prevHash"`
	Hash      string    `json:"hash"`
}

// Chain is the whole list of blocks, oldest first.
type Chain struct {
	Blocks []Block `json:"blocks"`
}

func hashBlock(b Block) string {
	data, _ := json.Marshal(struct {
		Index     int
		Timestamp time.Time
		Shipment  Shipment
		PrevHash  string
	}{b.Index, b.Timestamp, b.Shipment, b.PrevHash})
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func newBlock(index int, shipment Shipment, prevHash string) Block {
	b := Block{
		Index:     index,
		Timestamp: time.Now().UTC(),
		Shipment:  shipment,
		PrevHash:  prevHash,
	}
	b.Hash = hashBlock(b)
	return b
}

func seedShipments() []Shipment {
	return []Shipment{
		{
			ID: "shipment-001", FarmerName: "Amina Farms", ExporterName: "GreenExport Ltd",
			Destination: "Dubai", CropType: "Coffee", QuantityKg: 500, ValueUSD: 2400,
			Status: "READY_FOR_EXPORT", BankApprovalState: "PENDING",
		},
		{
			ID: "shipment-002", FarmerName: "Kiboko Growers", ExporterName: "EastPort Exports",
			Destination: "Riyadh", CropType: "Tea", QuantityKg: 700, ValueUSD: 3800,
			Status: "INSPECTED", BankApprovalState: "APPROVED",
		},
	}
}

// NewChain starts a chain with a first block and the two seed shipments.
func NewChain() *Chain {
	c := &Chain{}
	genesis := Shipment{ID: "genesis", FarmerName: "Minichain", ExporterName: "Minichain",
		Destination: "Addis Ababa", CropType: "Coffee", QuantityKg: 0, ValueUSD: 0,
		Status: "GENESIS", BankApprovalState: "APPROVED"}
	c.Blocks = append(c.Blocks, newBlock(0, genesis, "0"))
	for _, s := range seedShipments() {
		c.Blocks = append(c.Blocks, newBlock(len(c.Blocks), s, c.Blocks[len(c.Blocks)-1].Hash))
	}
	return c
}

// Add puts a new shipment on the end of the chain as a new block.
func (c *Chain) Add(s Shipment) Block {
	b := newBlock(len(c.Blocks), s, c.Blocks[len(c.Blocks)-1].Hash)
	c.Blocks = append(c.Blocks, b)
	return b
}

// Latest returns the newest version of a shipment, or false if it is not on the chain.
func (c *Chain) Latest(id string) (Shipment, bool) {
	for i := len(c.Blocks) - 1; i >= 0; i-- {
		if c.Blocks[i].Shipment.ID == id {
			return c.Blocks[i].Shipment, true
		}
	}
	return Shipment{}, false
}

// Shipments returns the newest version of every shipment, in first-seen order.
func (c *Chain) Shipments() []Shipment {
	var out []Shipment
	seen := map[string]bool{}
	for _, b := range c.Blocks {
		if b.Shipment.ID == "genesis" || seen[b.Shipment.ID] {
			continue
		}
		seen[b.Shipment.ID] = true
		latest, _ := c.Latest(b.Shipment.ID)
		out = append(out, latest)
	}
	return out
}

// Validate checks every link and every hash. It returns the first problem it finds.
func (c *Chain) Validate() error {
	if len(c.Blocks) == 0 {
		return fmt.Errorf("chain is empty")
	}
	for i, b := range c.Blocks {
		if b.Index != i {
			return fmt.Errorf("block %d has the wrong index", i)
		}
		if b.Hash != hashBlock(b) {
			return fmt.Errorf("block %d has a bad hash, it was changed", i)
		}
		if i == 0 {
			if b.PrevHash != "0" {
				return fmt.Errorf("first block has a bad previous hash")
			}
			continue
		}
		if b.PrevHash != c.Blocks[i-1].Hash {
			return fmt.Errorf("block %d is not linked to the block before it", i)
		}
	}
	return nil
}
