# UpdateObsTargetPolicy

This API is used to update the auto synchronization policy of a storage backend.

- Service: SFSTurbo (SFSTurbo)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --share_id
    required    string    path    File system ID
  --target_id
    required    string    path    Storage backend ID
  --policy.auto_export_policy.events.[N]
    optional    array<string>    body    Type of data automatically exported to the OBS bucket.
  --policy.auto_export_policy.prefix
    optional    string    body    The prefix to be matched in the storage backend.
  --policy.auto_export_policy.suffix
    optional    string    body    The suffix to be matched in the storage backend.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SFSTurbo UpdateObsTargetPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy": {
      "auto_export_policy": {
        "events": [
          {}
        ],
        "prefix": "string",
        "suffix": "string"
      }
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value",
    "target_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  target_id
    string    Storage backend ID
  policy.auto_export_policy.events.[N]
    array<string>    Type of data automatically exported to the OBS bucket.
  policy.auto_export_policy.prefix
    string    The prefix to be matched in the storage backend.
  policy.auto_export_policy.suffix
    string    The suffix to be matched in the storage backend.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "auto_export_policy": {
      "events": [
        "NEW",
        "CHANGED",
        "DELETED"
      ]
    }
  },
  "target_id": "xxxxxx-xxx-xxxx-xxxxxxx"
}
```
### Error response example (HTTP 404)

```json
{
  "errCode": "SFS.TURBO.0126",
  "errMsg": "target not found, not bound yet"
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
