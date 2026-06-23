set -e

CHAINCODE_NAME="DrugTarget"
CHAINCODE_PATH="../chaincode/" 
CHANNEL_NAME="mychannel"
CC_LANGUAGE="go"

echo "════════════════════════════════════════"
echo " Drug Target — Hyperledger Fabric Setup"
echo "════════════════════════════════════════"

# Step 1: Bring down any existing network 
echo ""
echo "▶ Step 1: Cleaning up old network..."
./network.sh down

# Step 2: Start network with CouchDB
echo ""
echo "▶ Step 2: Starting network with CouchDB..."
./network.sh up createChannel -ca -s couchdb -c ${CHANNEL_NAME}

# Step 3: Deploy chaincode 
echo ""
echo "▶ Step 3: Deploying chaincode '${CHAINCODE_NAME}'..."
./network.sh deployCC \
  -ccn ${CHAINCODE_NAME} \
  -ccp ${CHAINCODE_PATH} \
  -ccl ${CC_LANGUAGE}

echo ""
echo "✅ Chaincode deployed successfully!"
echo ""
echo "════════════════════════════════════════"
echo " Test with peer CLI:"
echo "════════════════════════════════════════"
echo ""
echo "# Set env for Org1:"
echo "export FABRIC_CFG_PATH=\${PWD}/../config/"
echo "export CORE_PEER_TLS_ENABLED=true"
echo "export CORE_PEER_LOCALMSPID=Org1MSP"
echo "export CORE_PEER_MSPCONFIGPATH=\${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp"
echo "export CORE_PEER_TLS_ROOTCERT_FILE=\${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt"
echo "export CORE_PEER_ADDRESS=localhost:7051"
echo ""
echo "# Invoke InitLedger:"
echo "peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --tls --cafile \"\${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem\" -C mychannel -n DrugTarget --peerAddresses localhost:7051 --tlsRootCertFiles \"\${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt\" --peerAddresses localhost:9051 --tlsRootCertFiles \"\${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt\" -c '{\"function\":\"InitLedger\",\"Args\":[]}'"
echo ""
echo "# Query target:"
echo "peer chaincode query -C mychannel -n DrugTarget -c '{\"Args\":[\"QueryTarget\",\"TGT-001\"]}'"
echo ""
echo "════════════════════════════════════════"
echo " Start API: cd ../Application && npm install && npm start"
echo "════════════════════════════════════════"