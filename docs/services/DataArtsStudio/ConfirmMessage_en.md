# ConfirmMessage

Confirms received notification messages and selects when to process the messages within a specified time range.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service/messages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --action
    optional    integer    body    Operation type. **0** indicates immediately and **1** indicates periodically.
  --message_id
    optional    string    body    Message ID
  --time
    optional    string    body    Expiry time for the API. This parameter is required only for periodic execution. By default, the expiry date is three days later than the current server time.
```

## Examples

1. Run `hcloud DataArtsStudio ConfirmMessage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ConfirmMessage --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": 1,
    "message_id": "value",
    "time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ConfirmMessage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
