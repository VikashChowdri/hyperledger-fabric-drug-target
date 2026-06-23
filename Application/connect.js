'use strict';

require('dotenv').config();
const { connect, hash, signers } = require('@hyperledger/fabric-gateway');
const grpc = require('@grpc/grpc-js');
const crypto = require('crypto');
const fs = require('fs');
const path = require('path');

const {
  MSP_ID,
  KEY_DIRECTORY_PATH,
  CERT_PATH,
  TLS_CERT_PATH,
  PEER_ENDPOINT,
  PEER_HOST_ALIAS,
} = process.env;

// Resolve all paths relative to the application/ folder
const appDir = path.resolve(__dirname, '..');

function resolvePath(p) {
  return path.resolve(appDir, p);
}

async function newGrpcConnection() {
  const tlsCertPath = resolvePath(TLS_CERT_PATH);
  console.log('TLS cert path:', tlsCertPath);

  if (!fs.existsSync(tlsCertPath)) {
    throw new Error(`TLS cert not found: ${tlsCertPath}`);
  }

  const tlsRootCert = fs.readFileSync(tlsCertPath);
  const tlsCredentials = grpc.credentials.createSsl(tlsRootCert);
  return new grpc.Client(PEER_ENDPOINT, tlsCredentials, {
    'grpc.ssl_target_name_override': PEER_HOST_ALIAS,
  });
}

async function newIdentity() {
  const certPath = resolvePath(CERT_PATH);
  console.log('Cert path:', certPath);

  if (!fs.existsSync(certPath)) {
    throw new Error(`Certificate not found: ${certPath}`);
  }

  const certPem = fs.readFileSync(certPath);
  return { mspId: MSP_ID, credentials: certPem };
}

async function newSigner() {
  const keyDirPath = resolvePath(KEY_DIRECTORY_PATH);
  console.log('Key directory:', keyDirPath);

  if (!fs.existsSync(keyDirPath)) {
    throw new Error(`Key directory not found: ${keyDirPath}`);
  }

  const keyFiles = fs.readdirSync(keyDirPath);
  if (keyFiles.length === 0) throw new Error('No private key found in keystore');

  const keyPem = fs.readFileSync(path.join(keyDirPath, keyFiles[0]));
  const privateKey = crypto.createPrivateKey(keyPem);
  return signers.newPrivateKeySigner(privateKey);
}

async function connectToFabric() {
  const client = await newGrpcConnection();
  const gateway = connect({
    client,
    identity: await newIdentity(),
    signer: await newSigner(),
    hash: hash.sha256,
  });

  const network = gateway.getNetwork(process.env.CHANNEL_NAME);
  const contract = network.getContract(process.env.CHAINCODE_NAME);

  return { gateway, client, contract };
}

module.exports = { connectToFabric };