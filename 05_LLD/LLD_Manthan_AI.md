# Manthan Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P1

## Overview
Manthan is the ML/AI Engine handling model training, serving, and MLOps.

## Architecture
- **Language:** Python (ML) + Go (serving)
- **Communication:** gRPC (9098)
- **Inference:** Triton Inference Server
- **Training:** MLflow + DVC

## Model Pipeline
```
Data (Lakshmi) → Feature Engineering → Training → Validation → Registry → Deployment (Triton)
```

## Model Types
| Model | Purpose | Framework | Update Freq |
|-------|---------|-----------|-------------|
| Price Prediction | LSTM/Transformer | PyTorch | Daily |
| Volatility Forecast | GARCH/LSTM | PyTorch | Weekly |
| Regime Classification | XGBoost | sklearn | Weekly |
| Anomaly Detection | Isolation Forest | sklearn | Monthly |
| Sentiment Analysis | BERT | HuggingFace | Daily |

## API
| Method | Endpoint | Description |
|--------|----------|-------------|
| `Predict` | gRPC unary | Model inference |
| `BatchPredict` | gRPC unary | Batch inference |
| `ListModels` | gRPC unary | Available models |
| `GetModelMetrics` | gRPC unary | Accuracy, drift, latency |
| `Health` | gRPC unary | Engine health |

## Performance
- Inference latency: < 50ms (GPU), < 200ms (CPU)
- Model update: Automated daily retraining
- A/B testing: Canary deployment with 10% traffic
