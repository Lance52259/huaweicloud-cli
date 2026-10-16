# RestoreInstance

This API is used to restore data to the original DB instance or an existing DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/recovery`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --source.instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --source.type
    required    string    body    **Definition**:
    Database engine.
    **Constraints**:
    N/A
    **Range**:
    GaussDB: GaussDB engine
    **Default Value**:
    N/A
  --target.instance_id
    required    string    body    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --source.backup_id
    optional    string    body    **Definition**:
    Backup ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --source.restore_time
    optional    string    body    **Definition**:
    Restoration time ranges.  For details, see [Table 4-386](#response_restore_time).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. Run `hcloud GaussDBforopenGauss RestoreInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss RestoreInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "source": {
      "backup_id": "value",
      "instance_id": "value",
      "restore_time": "value",
      "type": "value"
    },
    "target": {
      "instance_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss RestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
