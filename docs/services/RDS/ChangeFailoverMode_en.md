# ChangeFailoverMode

This API is used to change the data replication mode of primary/standby DB instances.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/failover/mode`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --mode
    required    string    body    Synchronization mode. Valid value:
     MySQL:
     - **async**: asynchronous
     - **semisync**: semi-synchronous
```

## Examples

```bash
hcloud RDS ChangeFailoverMode --cli-profile=profileName --project_id=value --instance_id=value --mode=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instanceId
    string    Instance ID
  replicationMode
    string    Synchronization mode
  workflowId
    string    Task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceId": "string",
  "replicationMode": "string",
  "workflowId": "string"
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
