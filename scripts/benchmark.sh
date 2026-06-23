# Measure throughput and latency of the Fabric network


API="http://localhost:3000/api/targets"
N=${1:-10}   # default 10 transactions

echo "════════════════════════════════════════════"
echo " Hyperledger Fabric — Performance Benchmark"
echo " Transactions to send: $N"
echo "════════════════════════════════════════════"

SUCCESS=0
FAIL=0
START=$(date +%s.%N)

for i in $(seq 1 $N); do
  ID="PERF-$(date +%s)-$i"
  STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST $API \
    -H "Content-Type: application/json" \
    -d "{\"targetID\":\"$ID\",\"proteinName\":\"TestProtein$i\",\"geneSymbol\":\"TP$i\",\"disease\":\"Benchmark Test\",\"confidenceScore\":0.75,\"modelUsed\":\"BenchmarkModel\"}")

  if [ "$STATUS" = "201" ]; then
    SUCCESS=$((SUCCESS+1))
    echo "  Tx $i: ✅ ($STATUS)"
  else
    FAIL=$((FAIL+1))
    echo "  Tx $i: ❌ ($STATUS)"
  fi
done

END=$(date +%s.%N)
TOTAL_TIME=$(echo "$END - $START" | bc)
TPS=$(echo "scale=2; $N / $TOTAL_TIME" | bc)
AVG_LATENCY=$(echo "scale=3; $TOTAL_TIME / $N" | bc)

echo ""
echo "════════════════════════════════════════════"
echo " RESULTS"
echo "════════════════════════════════════════════"
echo " Total transactions   : $N"
echo " Successful            : $SUCCESS"
echo " Failed                 : $FAIL"
echo " Total time             : ${TOTAL_TIME}s"
echo " Throughput (TPS)       : $TPS tx/sec"
echo " Avg latency/tx         : ${AVG_LATENCY}s"
echo "════════════════════════════════════════════"

echo ""
echo "▶ Cleaning up test data..."
curl -s http://localhost:3000/api/targets | python3 -c "
import json, sys
data = json.load(sys.stdin)
for item in data:
    rec = item.get('record', item)
    if rec.get('targetID','').startswith('PERF-'):
        print(rec['targetID'])
" | while read id; do
  curl -s -X DELETE http://localhost:3000/api/targets/$id > /dev/null
done
echo "✅ Cleanup done"