# BatchSyncMetadata

Metadata real-time synchronization interface

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/metadata/async-bulk`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio BatchSyncMetadata --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio BatchSyncMetadata --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "engine": "DLI",
    "engine_version": "string",
    "events": [
      {
        "event_message": {},
        "event_ts": 0,
        "event_type": "AddForeignKeyEvent"
      }
    ],
    "instance_id": "string",
    "project_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio BatchSyncMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
