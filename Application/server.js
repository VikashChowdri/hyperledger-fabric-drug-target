// server.js — Express REST API for Drug Target Identification
'use strict';

require('dotenv').config();
const express = require('express');
const bodyParser = require('body-parser');
const cors = require('cors');
const { connectToFabric } = require('./connect');

const app = express();
app.use(cors());
app.use(bodyParser.json());

// ─── Global contract reference ───────────────────────────────
let contract;
let gateway;
let client;

// ─────────────────────────────────────────────────────────────
//  Helper — decode Uint8Array result to JSON
// ─────────────────────────────────────────────────────────────
function decode(result) {
  const str = Buffer.from(result).toString('utf8');
  return str ? JSON.parse(str) : null;
}

// ─────────────────────────────────────────────────────────────
//  POST /api/targets
//  Store ML prediction on ledger
//  Body: { targetID, proteinName, geneSymbol, disease,
//          confidenceScore, modelUsed }
// ─────────────────────────────────────────────────────────────
app.post('/api/targets', async (req, res) => {
  try {
    const { targetID, proteinName, geneSymbol, disease, confidenceScore, modelUsed } = req.body;

    if (!targetID || !proteinName || !geneSymbol || !disease || confidenceScore === undefined || !modelUsed) {
      return res.status(400).json({ error: 'Missing required fields' });
    }

    await contract.submitTransaction(
      'StoreTarget',
      targetID,
      proteinName,
      geneSymbol,
      disease,
      confidenceScore.toString(),
      modelUsed
    );

    res.status(201).json({
      message: `Drug target ${targetID} stored on ledger successfully`,
      targetID,
    });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets/:id
//  Query a single drug target
// ─────────────────────────────────────────────────────────────
app.get('/api/targets/:id', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction('QueryTarget', req.params.id);
    res.json(decode(result));
  } catch (err) {
    res.status(404).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets
//  Get ALL targets (CouchDB)
// ─────────────────────────────────────────────────────────────
app.get('/api/targets', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction('GetAllTargets');
    res.json(decode(result) || []);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets/query/disease/:disease
//  Query by disease name (CouchDB rich query)
// ─────────────────────────────────────────────────────────────
app.get('/api/targets/query/disease/:disease', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction('QueryByDisease', req.params.disease);
    res.json(decode(result) || []);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets/query/status/:status
//  Query by status: Pending | Validated | Rejected
// ─────────────────────────────────────────────────────────────
app.get('/api/targets/query/status/:status', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction('QueryByStatus', req.params.status);
    res.json(decode(result) || []);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets/query/confidence/:minScore
//  Query targets with score >= minScore
// ─────────────────────────────────────────────────────────────
app.get('/api/targets/query/confidence/:minScore', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction(
      'QueryByMinConfidence',
      req.params.minScore
    );
    res.json(decode(result) || []);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  PATCH /api/targets/:id/status
//  Update validation status (Org2 validator)
//  Body: { status: "Validated" | "Rejected" | "Pending" }
// ─────────────────────────────────────────────────────────────
app.patch('/api/targets/:id/status', async (req, res) => {
  try {
    const { status } = req.body;
    if (!status) return res.status(400).json({ error: 'status is required' });

    await contract.submitTransaction('UpdateStatus', req.params.id, status);
    res.json({ message: `Status of ${req.params.id} updated to ${status}` });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  PATCH /api/targets/:id/score
//  Update confidence score
//  Body: { confidenceScore: 0.95 }
// ─────────────────────────────────────────────────────────────
app.patch('/api/targets/:id/score', async (req, res) => {
  try {
    const { confidenceScore } = req.body;
    if (confidenceScore === undefined) return res.status(400).json({ error: 'confidenceScore is required' });

    await contract.submitTransaction(
      'UpdateConfidenceScore',
      req.params.id,
      confidenceScore.toString()
    );
    res.json({ message: `Confidence score of ${req.params.id} updated to ${confidenceScore}` });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  DELETE /api/targets/:id
//  Delete a drug target
// ─────────────────────────────────────────────────────────────
app.delete('/api/targets/:id', async (req, res) => {
  try {
    await contract.submitTransaction('DeleteTarget', req.params.id);
    res.json({ message: `Drug target ${req.params.id} deleted` });
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  GET /api/targets/:id/history
//  Full audit trail for a drug target
// ─────────────────────────────────────────────────────────────
app.get('/api/targets/:id/history', async (req, res) => {
  try {
    const result = await contract.evaluateTransaction('GetHistory', req.params.id);
    res.json(decode(result) || []);
  } catch (err) {
    res.status(500).json({ error: err.message });
  }
});

// ─────────────────────────────────────────────────────────────
//  Health check
// ─────────────────────────────────────────────────────────────
app.get('/health', (req, res) => {
  res.json({ status: 'UP', network: 'Hyperledger Fabric Test Network' });
});

// ─────────────────────────────────────────────────────────────
//  Start server after connecting to Fabric
// ─────────────────────────────────────────────────────────────
async function main() {
  try {
    console.log('🔗 Connecting to Hyperledger Fabric...');
    const conn = await connectToFabric();
    contract = conn.contract;
    gateway = conn.gateway;
    client = conn.client;
    console.log('✅ Connected to Fabric network');

    const PORT = process.env.PORT || 3000;
    app.listen(PORT, () => {
      console.log(`🚀 Drug Target API running on http://localhost:${PORT}`);
      console.log(`   Channel  : ${process.env.CHANNEL_NAME}`);
      console.log(`   Chaincode: ${process.env.CHAINCODE_NAME}`);
    });

    // Graceful shutdown
    process.on('SIGINT', () => {
      gateway.close();
      client.close();
      console.log('\n🛑 Fabric connection closed');
      process.exit(0);
    });
  } catch (err) {
    console.error('❌ Failed to connect to Fabric:', err);
    process.exit(1);
  }
}

main();