# BatchDeleteServerTags

- This API is used to delete tags from a specified ECS in a batch.

- The Tag Management Service (TMS) uses this API to batch manage the tags of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 01 /v1/{{project_id}}/cloudservers/{{server_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --action
    required    string    body    Specifies the operation. (Only lowercase letters are supported.) For example, delete indicates the deletion operation.
  --tags.[N].key
    required    string    body    Specifies the tag key.
    
    Cannot be left blank.
    Must be unique for each resource.
    Contains a maximum of 36 characters.
    Must be unique and cannot be left blank.
  --tags.[N].value
    optional    string    body    Specifies the tag value.
    
    Contains a maximum of 43 characters.
```

## Examples

1. Run `hcloud ECS BatchDeleteServerTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS BatchDeleteServerTags --skeleton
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
hcloud ECS BatchDeleteServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
