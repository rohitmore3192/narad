# Narad Runbook — Manthan AI Engine

> **Status:** Approved | **Version:** 1.0 | **Audience:** SRE / ML Engineering / Data Science

## Overview

Manthan (Churning) is the P1 AI/ML Engine responsible for model training, deployment, inference serving, and GPU resource orchestration across the AlgoIQ platform.

| Property | Value |
|----------|-------|
| Criticality | P1 |
| Language | Python / Go |
| Port | 9099 (gRPC) |
| Health | `/health` endpoint |
| Logs | `/var/log/algoiq/manthan/` |
| GPU Support | NVIDIA CUDA 12.x |
| Model Registry | MLflow / Custom |

## Health Checks

```bash
# Quick health
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/Health
curl -s http://localhost:9099/health | jq .
systemctl status manthan-ai
nvidia-smi

# Deep diagnostics
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ListModels | jq .
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetInferenceStats | jq .
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetGPUStats | jq .
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetTrainingStatus | jq .
```

### Health Check Script

```bash
#!/bin/bash
# manthan-health-check.sh

MANTHAN_PORT=9099
echo "=== Manthan Health Check: $(date) ==="

echo -n "Process: "
systemctl is-active --quiet manthan-ai && echo "RUNNING" || echo "DOWN — CRITICAL"

echo "GPU Status:"
nvidia-smi --query-gpu=index,name,utilization.gpu,memory.used,memory.total,temperature.gpu \
  --format=csv,noheader

LATENCY=$(grpcurl -plaintext localhost:$MANTHAN_PORT \
  manthan.v1.ManthanService/GetInferenceStats 2>/dev/null | jq -r '.p99_ms')
echo "Inference p99 latency: ${LATENCY}ms"

FAILURES=$(grpcurl -plaintext localhost:$MANTHAN_PORT \
  manthan.v1.ManthanService/GetInferenceStats 2>/dev/null | jq -r '.failure_count_last_5min')
echo "Inference failures (5 min): $FAILURES"

echo "Active Models:"
grpcurl -plaintext localhost:$MANTHAN_PORT manthan.v1.ManthanService/ListModels 2>/dev/null | \
  jq -r '.models[] | "\(.name) v\(.version): \(.status) — \(.serving_status)"'
```

## Model Deployment

### Deployment Workflow

```
Model Training -> Model Registry -> Staging Validation -> Canary Deploy -> Production
                     |                                                     |
                     +------------------ Rollback <------------------------+
```

### Deploy New Model Version

```bash
# 1. Register model
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "2.3.0",
  "artifact_path": "s3://manthan-models/market-regime/v2.3.0/model.onnx",
  "framework": "ONNX",
  "metadata": {
    "training_date": "2026-07-18",
    "accuracy": 0.923,
    "f1_score": 0.89
  }
}' localhost:9099 manthan.v1.ManthanService/RegisterModel

# 2. Deploy to staging
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "2.3.0",
  "stage": "STAGING",
  "config": {"instances": 1, "gpu_enabled": false, "max_batch_size": 32, "timeout_ms": 500}
}' localhost:9099 manthan.v1.ManthanService/DeployModel

# 3. Validate staging
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "2.3.0",
  "stage": "STAGING",
  "test_data_path": "/data/test/market-regime-validation.parquet"
}' localhost:9099 manthan.v1.ManthanService/ValidateModel

# 4. Canary deploy (10% traffic for 30 min)
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "2.3.0",
  "stage": "PRODUCTION",
  "strategy": "CANARY",
  "traffic_split": 10,
  "duration_minutes": 30
}' localhost:9099 manthan.v1.ManthanService/DeployModel

# 5. Full rollout
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "2.3.0",
  "stage": "PRODUCTION",
  "strategy": "FULL",
  "traffic_split": 100
}' localhost:9099 manthan.v1.ManthanService/PromoteModel
```

### Rollback Model

```bash
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "rollback_to_version": "2.2.1",
  "reason": "Inference accuracy degradation detected in v2.3.0",
  "initiated_by": "ml-eng@company.com"
}' localhost:9099 manthan.v1.ManthanService/RollbackModel
```

## Inference Failures

### Diagnosis

```bash
# Recent failures
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetInferenceFailures | jq .

# Failure by model
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetInferenceFailureBreakdown | jq .

# Error logs for specific model
journalctl -u manthan-ai -n 200 | grep "market-regime" | grep -E "ERROR|FAIL"

# Queue depth
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetInferenceQueueDepth | jq .
```

### Common Issues

#### Input Validation Failure

```bash
# Log: "Invalid input shape: expected [1, 64, 10] got [1, 63, 10]"
grpcurl -plaintext -d '{"model_name": "market-regime-classifier", "version": "2.3.0"}' \
  localhost:9099 manthan.v1.ManthanService/GetModelSchema | jq .
# Fix upstream feature pipeline to match expected schema
```

#### Model Timeout

```bash
# Increase timeout
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "config_update": {"timeout_ms": 1000}
}' localhost:9099 manthan.v1.ManthanService/UpdateModelConfig
```

#### OOM During Inference

```bash
# Check GPU memory
nvidia-smi

# Options:
# 1. Reduce batch size
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "config_update": {"max_batch_size": 16}
}' localhost:9099 manthan.v1.ManthanService/UpdateModelConfig

# 2. Quantize model
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "quantization": "INT8"
}' localhost:9099 manthan.v1.ManthanService/QuantizeModel

# 3. Offload to CPU
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "config_update": {"gpu_enabled": false}
}' localhost:9099 manthan.v1.ManthanService/UpdateModelConfig
```

## Training Pipeline Issues

### Pipeline Diagnostics

```bash
# Active training jobs
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetTrainingStatus | jq .

# Training job details
grpcurl -plaintext -d '{"job_id": "TRAIN-12345"}' \
  localhost:9099 manthan.v1.ManthanService/GetTrainingJobDetails | jq .

# Live metrics
grpcurl -plaintext -d '{"job_id": "TRAIN-12345"}' \
  localhost:9099 manthan.v1.ManthanService/GetTrainingMetrics | jq .
```

### Common Training Issues

#### Data Pipeline Failure

```bash
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetFeatureStoreStatus | jq .
grpcurl -plaintext -d '{
  "dataset": "market-regime-training-v3",
  "checks": ["schema", "nulls", "distribution", "size"]
}' localhost:9099 manthan.v1.ManthanService/ValidateDataset
```

#### Training Job Stuck

```bash
# Check progress
grpcurl -plaintext -d '{"job_id": "TRAIN-12345"}' \
  localhost:9099 manthan.v1.ManthanService/GetTrainingProgress | jq .

# Terminate if stuck > 30 min
grpcurl -plaintext -d '{
  "job_id": "TRAIN-12345",
  "action": "TERMINATE",
  "reason": "Training job stuck — no progress for 30 minutes"
}' localhost:9099 manthan.v1.ManthanService/ManageTrainingJob

# Resume from checkpoint
grpcurl -plaintext -d '{
  "job_id": "TRAIN-12345",
  "action": "RESUME_FROM_CHECKPOINT"
}' localhost:9099 manthan.v1.ManthanService/ManageTrainingJob
```

#### Poor Model Quality

```bash
grpcurl -plaintext -d '{"job_id": "TRAIN-12345"}' \
  localhost:9099 manthan.v1.ManthanService/GetTrainingMetrics | jq '.evaluation'

# Abort if below threshold
grpcurl -plaintext -d '{
  "job_id": "TRAIN-12345",
  "action": "ABORT",
  "reason": "Validation accuracy (0.65) below minimum threshold (0.80)"
}' localhost:9099 manthan.v1.ManthanService/ManageTrainingJob
```

### Scheduled Pipelines

```bash
# List pipelines
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ListTrainingPipelines | jq .

# Trigger manually
grpcurl -plaintext -d '{"pipeline_name": "daily-market-regime-retrain"}' \
  localhost:9099 manthan.v1.ManthanService/TriggerTrainingPipeline

# Update schedule
grpcurl -plaintext -d '{
  "pipeline_name": "daily-market-regime-retrain",
  "schedule": "0 18 * * 1-5",
  "config": {"training_data_days": 90, "validation_split": 0.2}
}' localhost:9099 manthan.v1.ManthanService/UpdateTrainingPipeline
```

## GPU Resource Monitoring

```bash
# GPU status
nvidia-smi --query-gpu=timestamp,name,pci.bus_id,driver_version,pstate,temperature.gpu,\
utilization.gpu,utilization.memory,memory.total,memory.free,memory.used \
  --format=csv

# GPU process listing
nvidia-smi pmon -c 1

# GPU health via DCGM
dcgmi health -s -g 0
dcgmi diag -r 1 -g 0
```

### GPU Alert Thresholds

| Metric | Warning | Critical |
|--------|---------|----------|
| GPU Memory Used | > 80% | > 95% |
| GPU Temperature | > 80 C | > 85 C |
| GPU Power Draw | > 90% TDP | > 100% TDP |
| GPU ECC Errors | > 0 | > 10/min |

### GPU Troubleshooting

```bash
# GPU not detected
lsmod | grep nvidia
dmesg | grep -i nvidia

# Reset GPU (if hung)
nvidia-smi -r  # Requires root

# Force release GPU memory
fuser -v /dev/nvidia*
```

## Restart Procedures

### Graceful Restart

```bash
# 1. Check active training
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/GetTrainingStatus | jq .

# 2. Pause all operations
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/PauseAll

# 3. Drain in-flight inferences (timeout: 30s)
for i in $(seq 1 30); do
  INFLIGHT=$(grpcurl -plaintext localhost:9099 \
    manthan.v1.ManthanService/GetInferenceQueueDepth | jq -r '.in_flight')
  if [ "$INFLIGHT" -eq 0 ]; then break; fi
  sleep 1
done

# 4. Checkpoint training jobs
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/CheckpointAllTraining

# 5. Stop and start
systemctl stop manthan-ai
systemctl start manthan-ai

# 6. Resume
sleep 10
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ResumeAll
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ResumeTrainingFromCheckpoints
```

### Hard Restart

```bash
systemctl stop manthan-ai
sleep 5
systemctl start manthan-ai
sleep 10
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ListModels | jq .
```

## Model Registry Management

```bash
# List models
grpcurl -plaintext localhost:9099 manthan.v1.ManthanService/ListRegisteredModels | jq .

# Archive deprecated model
grpcurl -plaintext -d '{
  "model_name": "market-regime-classifier",
  "version": "1.5.0",
  "action": "ARCHIVE"
}' localhost:9099 manthan.v1.ManthanService/ManageModelRegistry

# Model lineage
grpcurl -plaintext -d '{"model_name": "market-regime-classifier"}' \
  localhost:9099 manthan.v1.ManthanService/GetModelLineage | jq .
```

## Escalation Path

| Condition | Severity | Action |
|-----------|----------|--------|
| Manthan process down | Sev 2 | Page ML engineering; AI features unavailable |
| Production model serving failed | Sev 2 | Rollback model; investigate |
| Inference error rate > 5% | Sev 2 | Investigate model/deployment |
| GPU memory > 95% | Sev 2 | Offload models or scale GPU |
| GPU temperature > 85 C | Sev 2 | Thermal throttle; investigate cooling |
| Training pipeline failed | Sev 3 | Investigate within 4 hours |
| Inference latency > 200ms | Sev 3 | Performance tuning |

## Related Documentation

- [RB_Engines.md](RB_Engines.md) — General Engine Operations
- [RB_Ganesh.md](RB_Ganesh.md) — Ganesh Analytics Engine
- [Troubleshooting.md](Troubleshooting.md) — General Troubleshooting
