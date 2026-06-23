package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ─────────────────────────────────────────────
//  Data Structures
// ─────────────────────────────────────────────

// DrugTarget represents an ML-identified drug target stored on-ledger
type DrugTarget struct {
	TargetID        string  `json:"targetID"`
	ProteinName     string  `json:"proteinName"`
	GeneSymbol      string  `json:"geneSymbol"`
	Disease         string  `json:"disease"`
	ConfidenceScore float64 `json:"confidenceScore"`
	ModelUsed       string  `json:"modelUsed"`
	PredictedBy     string  `json:"predictedBy"`
	Timestamp       string  `json:"timestamp"`
	Status          string  `json:"status"` // Pending | Validated | Rejected
	DocType         string  `json:"docType"` // for CouchDB rich queries
}

// HistoryRecord wraps a historic ledger state
type HistoryRecord struct {
	TxID      string      `json:"txID"`
	Timestamp string      `json:"timestamp"`
	IsDelete  bool        `json:"isDelete"`
	Record    *DrugTarget `json:"record"`
}

// QueryResult wraps a key-value result from CouchDB range/ad-hoc queries
type QueryResult struct {
	Key    string      `json:"key"`
	Record *DrugTarget `json:"record"`
}

// ─────────────────────────────────────────────
//  SmartContract
// ─────────────────────────────────────────────

// SmartContract provides functions for managing drug targets
type SmartContract struct {
	contractapi.Contract
}

// ─────────────────────────────────────────────
//  InitLedger — seed demo data
// ─────────────────────────────────────────────

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	targets := []DrugTarget{
		{
			TargetID:        "TGT-001",
			ProteinName:     "EGFR",
			GeneSymbol:      "EGFR",
			Disease:         "Lung Cancer",
			ConfidenceScore: 0.94,
			ModelUsed:       "RandomForest",
			PredictedBy:     "Org1MSP",
			Timestamp:       time.Now().Format(time.RFC3339),
			Status:          "Validated",
			DocType:         "drugTarget",
		},
		{
			TargetID:        "TGT-002",
			ProteinName:     "HER2",
			GeneSymbol:      "ERBB2",
			Disease:         "Breast Cancer",
			ConfidenceScore: 0.87,
			ModelUsed:       "XGBoost",
			PredictedBy:     "Org1MSP",
			Timestamp:       time.Now().Format(time.RFC3339),
			Status:          "Pending",
			DocType:         "drugTarget",
		},
		{
			TargetID:        "TGT-003",
			ProteinName:     "BCR-ABL",
			GeneSymbol:      "ABL1",
			Disease:         "Chronic Myeloid Leukemia",
			ConfidenceScore: 0.91,
			ModelUsed:       "DeepLearning",
			PredictedBy:     "Org2MSP",
			Timestamp:       time.Now().Format(time.RFC3339),
			Status:          "Validated",
			DocType:         "drugTarget",
		},
	}

	for _, target := range targets {
		targetJSON, err := json.Marshal(target)
		if err != nil {
			return err
		}
		err = ctx.GetStub().PutState(target.TargetID, targetJSON)
		if err != nil {
			return fmt.Errorf("failed to put to world state: %v", err)
		}
	}
	return nil
}

// ─────────────────────────────────────────────
//  StoreTarget — store ML prediction on ledger
// ─────────────────────────────────────────────

func (s *SmartContract) StoreTarget(
	ctx contractapi.TransactionContextInterface,
	targetID string,
	proteinName string,
	geneSymbol string,
	disease string,
	confidenceScore float64,
	modelUsed string,
) error {
	// Check duplicate
	exists, err := s.TargetExists(ctx, targetID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("drug target %s already exists", targetID)
	}

	// Get caller identity (MSP ID)
	clientMSP, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get client MSP ID: %v", err)
	}

	target := DrugTarget{
		TargetID:        targetID,
		ProteinName:     proteinName,
		GeneSymbol:      geneSymbol,
		Disease:         disease,
		ConfidenceScore: confidenceScore,
		ModelUsed:       modelUsed,
		PredictedBy:     clientMSP,
		Timestamp:       time.Now().Format(time.RFC3339),
		Status:          "Pending",
		DocType:         "drugTarget",
	}

	targetJSON, err := json.Marshal(target)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(targetID, targetJSON)
}

// ─────────────────────────────────────────────
//  QueryTarget — retrieve a single drug target
// ─────────────────────────────────────────────

func (s *SmartContract) QueryTarget(
	ctx contractapi.TransactionContextInterface,
	targetID string,
) (*DrugTarget, error) {
	targetJSON, err := ctx.GetStub().GetState(targetID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if targetJSON == nil {
		return nil, fmt.Errorf("drug target %s does not exist", targetID)
	}

	var target DrugTarget
	err = json.Unmarshal(targetJSON, &target)
	if err != nil {
		return nil, err
	}

	return &target, nil
}

// ─────────────────────────────────────────────
//  UpdateStatus — Org2 validates or rejects
// ─────────────────────────────────────────────

func (s *SmartContract) UpdateStatus(
	ctx contractapi.TransactionContextInterface,
	targetID string,
	newStatus string,
) error {
	target, err := s.QueryTarget(ctx, targetID)
	if err != nil {
		return err
	}

	// Only allow valid statuses
	if newStatus != "Validated" && newStatus != "Rejected" && newStatus != "Pending" {
		return fmt.Errorf("invalid status: %s. Must be Pending | Validated | Rejected", newStatus)
	}

	target.Status = newStatus
	target.Timestamp = time.Now().Format(time.RFC3339)

	targetJSON, err := json.Marshal(target)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(targetID, targetJSON)
}

// ─────────────────────────────────────────────
//  UpdateConfidenceScore — update ML score
// ─────────────────────────────────────────────

func (s *SmartContract) UpdateConfidenceScore(
	ctx contractapi.TransactionContextInterface,
	targetID string,
	newScore float64,
) error {
	target, err := s.QueryTarget(ctx, targetID)
	if err != nil {
		return err
	}

	if newScore < 0 || newScore > 1 {
		return fmt.Errorf("confidence score must be between 0 and 1")
	}

	target.ConfidenceScore = newScore
	target.Timestamp = time.Now().Format(time.RFC3339)

	targetJSON, err := json.Marshal(target)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(targetID, targetJSON)
}

// ─────────────────────────────────────────────
//  DeleteTarget — remove a drug target
// ─────────────────────────────────────────────

func (s *SmartContract) DeleteTarget(
	ctx contractapi.TransactionContextInterface,
	targetID string,
) error {
	exists, err := s.TargetExists(ctx, targetID)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("drug target %s does not exist", targetID)
	}

	return ctx.GetStub().DelState(targetID)
}

// ─────────────────────────────────────────────
//  GetAllTargets — CouchDB: get all records
// ─────────────────────────────────────────────

func (s *SmartContract) GetAllTargets(
	ctx contractapi.TransactionContextInterface,
) ([]*QueryResult, error) {
	query := `{"selector":{"docType":"drugTarget"}}`
	return s.executeRichQuery(ctx, query)
}

// ─────────────────────────────────────────────
//  QueryByDisease — CouchDB rich query
// ─────────────────────────────────────────────

func (s *SmartContract) QueryByDisease(
	ctx contractapi.TransactionContextInterface,
	disease string,
) ([]*QueryResult, error) {
	query := fmt.Sprintf(
		`{"selector":{"docType":"drugTarget","disease":"%s"}}`,
		disease,
	)
	return s.executeRichQuery(ctx, query)
}

// ─────────────────────────────────────────────
//  QueryByStatus — CouchDB rich query
// ─────────────────────────────────────────────

func (s *SmartContract) QueryByStatus(
	ctx contractapi.TransactionContextInterface,
	status string,
) ([]*QueryResult, error) {
	query := fmt.Sprintf(
		`{"selector":{"docType":"drugTarget","status":"%s"}}`,
		status,
	)
	return s.executeRichQuery(ctx, query)
}

// ─────────────────────────────────────────────
//  QueryByMinConfidence — score >= threshold
// ─────────────────────────────────────────────

func (s *SmartContract) QueryByMinConfidence(
	ctx contractapi.TransactionContextInterface,
	minScore float64,
) ([]*QueryResult, error) {
	query := fmt.Sprintf(
		`{"selector":{"docType":"drugTarget","confidenceScore":{"$gte":%f}}}`,
		minScore,
	)
	return s.executeRichQuery(ctx, query)
}

// ─────────────────────────────────────────────
//  GetHistory — full audit trail for a target
// ─────────────────────────────────────────────

func (s *SmartContract) GetHistory(
	ctx contractapi.TransactionContextInterface,
	targetID string,
) ([]*HistoryRecord, error) {
	resultsIterator, err := ctx.GetStub().GetHistoryForKey(targetID)
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var records []*HistoryRecord
	for resultsIterator.HasNext() {
		response, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		record := &HistoryRecord{
			TxID:      response.TxId,
			Timestamp: time.Unix(response.Timestamp.Seconds, 0).UTC().Format(time.RFC3339),
			IsDelete:  response.IsDelete,
		}

		if !response.IsDelete {
			var target DrugTarget
			err = json.Unmarshal(response.Value, &target)
			if err != nil {
				return nil, err
			}
			record.Record = &target
		}

		records = append(records, record)
	}

	return records, nil
}

// ─────────────────────────────────────────────
//  TargetExists — helper
// ─────────────────────────────────────────────

func (s *SmartContract) TargetExists(
	ctx contractapi.TransactionContextInterface,
	targetID string,
) (bool, error) {
	targetJSON, err := ctx.GetStub().GetState(targetID)
	if err != nil {
		return false, err
	}
	return targetJSON != nil, nil
}

// ─────────────────────────────────────────────
//  executeRichQuery — CouchDB helper
// ─────────────────────────────────────────────

func (s *SmartContract) executeRichQuery(
	ctx contractapi.TransactionContextInterface,
	query string,
) ([]*QueryResult, error) {
	resultsIterator, err := ctx.GetStub().GetQueryResult(query)
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var results []*QueryResult
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var target DrugTarget
		err = json.Unmarshal(queryResponse.Value, &target)
		if err != nil {
			return nil, err
		}

		results = append(results, &QueryResult{
			Key:    queryResponse.Key,
			Record: &target,
		})
	}

	return results, nil
}

// ─────────────────────────────────────────────
//  main
// ─────────────────────────────────────────────

func main() {
	chaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		log.Panicf("Error creating drug-target chaincode: %v", err)
	}

	if err := chaincode.Start(); err != nil {
		log.Panicf("Error starting drug-target chaincode: %v", err)
	}
}