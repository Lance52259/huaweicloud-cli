# BatchDeleteTags

This API is used to delete resource tags (stream tags). This API is idempotent. If the deleted tag does not exist, the deletion is considered successful by default. The tag character set range is not verified during tag deletion. When you delete tags, the tags structure cannot be missing, and the key cannot be left blank or be an empty string.

- Service: DIS (DIS)
- API Version: v2
- Request: `POST 01 /v2/{{project_id}}/stream/{{stream_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --stream_id
    required    string    path    Stream ID
  --action
    required    string    body    Operation to be performed. The value can be **delete** only.
    
    - **delete**: batch deletion
  --tags.[N].key
    optional    string    body    Tag key.
    
    - It cannot be left blank.
    
    - It must be unique for each resource.
    
    - It can contain uppercase and lowercase letters, digits, hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
  --tags.[N].value
    optional    string    body    Value.
    
    - It can contain a maximum of 43 characters.
    
    - It can contain uppercase and lowercase letters, digits, periods (.), hyphens (-), underscores (_), and Unicode characters (\u4E00-\u9FFF).
    
    - It can only contain digits, letters, hyphens (-), and underscores (_).
```

## Examples

1. Run `hcloud DIS BatchDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DIS BatchDeleteTags --skeleton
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
    "stream_id": "value"
  }
}
```

```bash
hcloud DIS BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
