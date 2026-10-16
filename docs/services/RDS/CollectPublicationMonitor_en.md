# CollectPublicationMonitor

This API is used to query monitoring information of a DB instance's publication.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/replication/publications/{{publication_id}}/monitor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --publication_id
    required    string    path    Publication ID.
```

## Examples

```bash
hcloud RDS CollectPublicationMonitor --cli-profile=profileName --project_id=value --instance_id=value --publication_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "average_latency": 1,
  "best_latency": 0,
  "last_dist_sync": "2023-01-05T08:00:00+0800",
  "replicated_transactions": 0,
  "replication_rate_trans": 66.67,
  "status": "in_progress",
  "worst_latency": 12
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
