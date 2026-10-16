# Restore2Exist

Restore to Exist

- Service: DDM (DDM)
- API Version: v1
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/backups/recovery`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --data_node_relations.[N].source_instance_id
    required    string    body    source instance id
  --data_node_relations.[N].target_instance_id
    required    string    body    target instance id
  --source.restore_time
    required    number    body    restore time
  --target.instance_id
    required    string    body    instance id
```

## Examples

1. Run `hcloud DDM Restore2Exist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDM Restore2Exist --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "data_node_relations": [
      {
        "source_instance_id": "value",
        "target_instance_id": "value"
      }
    ],
    "source": {
      "restore_time": 1
    },
    "target": {
      "instance_id": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDM Restore2Exist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Parameter Explanation**:
    
    workflow ID.
    
    **Parameter Range**:
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "0b063c71-364f-4012-95c9-576dfedf350"
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
