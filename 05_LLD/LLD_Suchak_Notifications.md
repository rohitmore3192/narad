# Suchak Engine — Low-Level Design

> **Status:** Approved | **Version:** 1.0 | **Criticality:** P1

## Overview
Suchak is the Notifications Engine delivering multi-channel alerts via Push, SMS, Email, Slack, Voice.

## Architecture
- **Language:** Go
- **Communication:** gRPC (9095), Kafka consumer
- **Channels:** Push (FCM/APNs), SMS (Twilio), Email (SMTP/SendGrid), Slack (Webhook), Teams (Webhook), Voice (Twilio), WhatsApp (Business API), PagerDuty

## Priority Routing
```
Critical → All Channels + Repeat every 5min until acknowledged
High     → Push + SMS + Slack + Email
Medium   → Slack + Email
Low      → Email (digest)
```

## API
| Method | Endpoint | Description |
|--------|----------|-------------|
| `SendNotification` | gRPC unary | Send to specified channels |
| `Broadcast` | gRPC unary | Send to all channels |
| `GetDeliveryStatus` | gRPC unary | Check delivery |
| `ChannelConfig` | gRPC unary | Configure channel |
| `Health` | gRPC unary | Engine health |

## Rate Limits
- SMS: 10/min per user, 100/min system
- Email: 60/min per domain
- Push: 30/min per device
