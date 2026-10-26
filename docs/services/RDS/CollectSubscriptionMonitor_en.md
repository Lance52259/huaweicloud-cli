# CollectSubscriptionMonitor

This API is used to query monitoring information of a DB instance's subscription.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/subscriptions/{{subscription_id}}/monitor`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --subscription_id
    required    string    path    Subscription ID.
```

## Examples

```bash
hcloud RDS CollectSubscriptionMonitor --cli-profile=profileName --project_id=value --instance_id=value --subscription_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agent_not_running": 0,
  "estimated_process_time": 0,
  "last_dist_sync": "2023-01-05T08:00:00+0800",
  "latency": 1,
  "pending_cmd_count": 0,
  "status": "succeeded"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
