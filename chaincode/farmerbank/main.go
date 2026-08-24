package main

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ShipmentAsset is a simple asset representing a farmer export shipment.
type ShipmentAsset struct {
	ID                string  `json:"ID"`
	FarmerName        string  `json:"farmerName"`
	ExporterName      string  `json:"exporterName"`
	Destination       string  `json:"destination"`
	CropType          string  `json:"cropType"`
	QuantityKg        int     `json:"quantityKg"`
	Status            string  `json:"status"`
	BankApprovalState string  `json:"bankApprovalState"`
	ValueUSD          float64 `json:"valueUSD"`
}

// FarmerBankContract defines smart contract methods.
type FarmerBankContract struct {
	contractapi.Contract
}

func (s *FarmerBankContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	assets := []ShipmentAsset{
		{
			ID:                "shipment-001",
			FarmerName:        "Amina Farms",
			ExporterName:      "GreenExport Ltd",
			Destination:       "Dubai",
			CropType:          "Coffee",
			QuantityKg:        500,
			Status:            "READY_FOR_EXPORT",
			BankApprovalState: "PENDING",
			ValueUSD:          2400,
		},
		{
			ID:                "shipment-002",
			FarmerName:        "Kiboko Growers",
			ExporterName:      "EastPort Exports",
			Destination:       "Riyadh",
			CropType:          "Tea",
			QuantityKg:        700,
			Status:            "INSPECTED",
			BankApprovalState: "APPROVED",
			ValueUSD:          3800,
		},
	}

	for _, asset := range assets {
		data, err := ctx.GetStub().GetState(asset.ID)
		if err != nil {
			return fmt.Errorf("failed to read state for %s: %w", asset.ID, err)
		}
		if data == nil {
			assetJSON, err := json.Marshal(asset)
			if err != nil {
				return err
			}
			if err = ctx.GetStub().PutState(asset.ID, assetJSON); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *FarmerBankContract) CreateShipment(ctx contractapi.TransactionContextInterface, id, farmerName, exporterName, destination, cropType string, quantityKg int, valueUSD float64) error {
	if id == "" {
		return fmt.Errorf("shipment ID is required")
	}

	exists, err := ctx.GetStub().GetState(id)
	if err != nil {
		return err
	}
	if exists != nil {
		return fmt.Errorf("shipment %s already exists", id)
	}

	asset := ShipmentAsset{
		ID:                id,
		FarmerName:        farmerName,
		ExporterName:      exporterName,
		Destination:       destination,
		CropType:          cropType,
		QuantityKg:        quantityKg,
		Status:            "CREATED",
		BankApprovalState: "PENDING",
		ValueUSD:          valueUSD,
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

func (s *FarmerBankContract) GetShipment(ctx contractapi.TransactionContextInterface, id string) (*ShipmentAsset, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("shipment %s not found", id)
	}

	var asset ShipmentAsset
	if err := json.Unmarshal(data, &asset); err != nil {
		return nil, err
	}
	return &asset, nil
}

func (s *FarmerBankContract) ApproveShipmentByBank(ctx contractapi.TransactionContextInterface, id string, approved bool) error {
	asset, err := s.GetShipment(ctx, id)
	if err != nil {
		return err
	}

	if approved {
		asset.BankApprovalState = "APPROVED"
		asset.Status = "BANK_APPROVED"
	} else {
		asset.BankApprovalState = "REJECTED"
		asset.Status = "BANK_REJECTED"
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}
	return ctx.GetStub().PutState(id, assetJSON)
}

func (s *FarmerBankContract) GetAllShipments(ctx contractapi.TransactionContextInterface) ([]*ShipmentAsset, error) {
	results, err := ctx.GetStub().GetStateByRange("", "zzzz")
	if err != nil {
		return nil, err
	}
	defer results.Close()

	var assets []*ShipmentAsset
	for results.HasNext() {
		queryResponse, err := results.Next()
		if err != nil {
			return nil, err
		}

		var asset ShipmentAsset
		if err := json.Unmarshal(queryResponse.Value, &asset); err != nil {
			return nil, err
		}
		assets = append(assets, &asset)
	}

	return assets, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&FarmerBankContract{})
	if err != nil {
		panic(fmt.Sprintf("Error creating chaincode: %v", err))
	}

	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("Error starting chaincode: %v", err))
	}
}
