# BatchDeleteBaremetalServerTags

This API is used to delete tags from a specified BMS in batches.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/{{server_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the BMS ID. You can obtain the BMS ID from the BMS console or using the Querying BMSs (Native OpenStack API) API.
  --action
    required    string    body    Specifies the operation (only lowercase letters are supported). For example, create indicates the creation operation.
  --tags.[N].key
    required    string    body    Specifies the tag key.
    
    - It contains a maximum of 36128 Unicode characters and cannot be empty.
    
    - It cannot contain ASCII characters (0–31) or special characters =*<>\,|/
    
    - The tag key of a BMS must be unique.
    Specifies the tag key.
  --tags.[N].value
    optional    string    body    Specifies the tag value.
    
    - Each value contains a maximum of 43255 Unicode characters and can be an empty string.
    
    - It cannot contain ASCII characters (0–31) or special characters =*<>\,|/
    
    - It cannot contain ASCII characters (0–31) or special characters =*<>\,|
```

## Examples

1. Run `hcloud BMS BatchDeleteBaremetalServerTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS BatchDeleteBaremetalServerTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud BMS BatchDeleteBaremetalServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
