# Store all 20 demo drug targets on the blockchain
# Run AFTER the API is started: npm start

API="http://localhost:3000/api/targets"

echo "════════════════════════════════════════════"
echo " Seeding 20 Drug Targets onto Fabric Ledger"
echo "════════════════════════════════════════════"

store() {
  local ID=$1 PROTEIN=$2 GENE=$3 DISEASE=$4 SCORE=$5 MODEL=$6
  echo -n "▶ Storing $ID ($PROTEIN — $DISEASE)... "
  STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST $API \
    -H "Content-Type: application/json" \
    -d "{\"targetID\":\"$ID\",\"proteinName\":\"$PROTEIN\",\"geneSymbol\":\"$GENE\",\"disease\":\"$DISEASE\",\"confidenceScore\":$SCORE,\"modelUsed\":\"$MODEL\"}")
  if [ "$STATUS" = "201" ]; then echo "✅"; else echo "⚠ (status $STATUS)"; fi
  sleep 0.5
}

store "T001" "EGFR"    "EGFR"   "Lung Cancer"                       0.94 "RandomForest"
store "T002" "TNF"     "TNF"    "Rheumatoid Arthritis"              0.88 "XGBoost"
store "T003" "APOE"    "APOE"   "Alzheimer's Disease"               0.76 "DeepLearning"
store "T004" "HER2"    "ERBB2"  "Breast Cancer"                     0.91 "NeuralNetwork"
store "T005" "BCR-ABL" "ABL1"   "Chronic Myeloid Leukemia"         0.93 "SVM"
store "T006" "PD-L1"   "CD274"  "Melanoma"                          0.89 "RandomForest"
store "T007" "VEGFR2"  "KDR"    "Colorectal Cancer"                 0.82 "XGBoost"
store "T008" "BRAF"    "BRAF"   "Thyroid Cancer"                    0.87 "DeepLearning"
store "T009" "CDK4"    "CDK4"   "Glioblastoma"                      0.79 "NeuralNetwork"
store "T010" "JAK2"    "JAK2"   "Myelofibrosis"                     0.85 "RandomForest"
store "T011" "ALK"     "ALK"    "Non-Small Cell Lung Cancer"        0.90 "XGBoost"
store "T012" "IDH1"    "IDH1"   "Acute Myeloid Leukemia"           0.83 "SVM"
store "T013" "FLT3"    "FLT3"   "Acute Myeloid Leukemia"           0.86 "DeepLearning"
store "T014" "PARP1"   "PARP1"  "Ovarian Cancer"                    0.92 "NeuralNetwork"
store "T015" "AR"      "AR"     "Prostate Cancer"                   0.88 "RandomForest"
store "T016" "mTOR"    "MTOR"   "Renal Cell Carcinoma"             0.81 "XGBoost"
store "T017" "BTK"     "BTK"    "Waldenstrom Macroglobulinemia"     0.87 "SVM"
store "T018" "SMO"     "SMO"    "Basal Cell Carcinoma"              0.78 "DeepLearning"
store "T019" "CDK9"    "CDK9"   "Diffuse Large B-cell Lymphoma"    0.80 "NeuralNetwork"
store "T020" "RET"     "RET"    "Medullary Thyroid Cancer"          0.95 "RandomForest"

echo ""
echo "════════════════════════════════════════════"
echo " Done! Verify with:"
echo "   curl http://localhost:3000/api/targets"
echo "════════════════════════════════════════════"