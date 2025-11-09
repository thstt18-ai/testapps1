
# Production Deployment Checklist

## Pre-Deployment

- [ ] All environment variables set (run `make check-env`)
- [ ] ConvertAPI account active with sufficient credits
- [ ] RapidAPI account created
- [ ] Telegram bot configured
- [ ] Kubernetes cluster accessible
- [ ] Docker registry accessible
- [ ] Domain/SSL configured (if using custom domain)

## Security

- [ ] RAPID_SECRET is strong (16+ characters)
- [ ] All secrets stored in Kubernetes Secrets
- [ ] CORS configured for production domains only
- [ ] Rate limiting enabled (1000 req/hour per IP)
- [ ] ConvertAPI token has appropriate limits

## Monitoring

- [ ] Prometheus scraping metrics
- [ ] Grafana dashboard imported
- [ ] Loki collecting logs
- [ ] Telegram alerts configured
- [ ] Daily reports working

## FinOps

- [ ] Cost per call configured ($0.008)
- [ ] Daily cost limit set ($20)
- [ ] Alert threshold set (10,000 calls)
- [ ] Cost guard script scheduled

## Performance

- [ ] Resource limits configured (600m CPU, 300Mi RAM)
- [ ] HPA configured (3-30 replicas)
- [ ] Connection pooling enabled
- [ ] Cache configured (64 MB)

## Testing

- [ ] Smoke tests passing
- [ ] Load tests completed
- [ ] Failover tested
- [ ] Rollback procedure tested

## RapidAPI Setup

- [ ] API published on Hub
- [ ] Pricing configured ($0.01/call)
- [ ] Over-usage limits set ($0.01/call)
- [ ] Daily limit set (10,000 calls)
- [ ] Auto-sync enabled for OpenAPI spec

## Post-Deployment

- [ ] Monitor metrics for 24h
- [ ] Verify Telegram reports
- [ ] Check cost tracking
- [ ] Review error logs
- [ ] Test A/B pricing (if enabled)

## Rollback Plan

If something goes wrong:

```bash
# Quick rollback
make rollback

# Or manual
kubectl rollout undo deployment/rapidgate
kubectl rollout status deployment/rapidgate
```

## Emergency Shutdown

```bash
# Scale to 0 replicas
kubectl scale deployment rapidgate --replicas=0

# Or full destroy
make destroy
```

## Support Contacts

- ConvertAPI: support@convertapi.com
- RapidAPI: support@rapidapi.com
- Telegram: Your bot @username
