# BatchSyncMetadata

Metadata real-time synchronization interface

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/metadata/async-bulk`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    optional    string    body    engine service name,DLI DWS MRS
  --engine_version
    optional    string    body    Engine version information
  --events.[N].event_message
    optional    object    body    event message,Map<String,Object>
  --events.[N].event_ts
    optional    integer    body    Timestamp when the event occurred
  --events.[N].event_type
    optional    string    body    eventType
  --instance_id
    optional    string    body    The instance ID of the engine,MRS DWS is must
  --project_id
    optional    string    body    projectId,DLI is must
```

## Examples

1. Run `hcloud DataArtsStudio BatchSyncMetadata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchSyncMetadata --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "engine": "value",
    "engine_version": "value",
    "events": [
      {
        "event_message": "value",
        "event_ts": 1,
        "event_type": "value"
      }
    ],
    "instance_id": "value",
    "project_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio BatchSyncMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    is success
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
