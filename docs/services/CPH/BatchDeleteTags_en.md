# BatchDeleteTags

This API is used to delete tags.

- Service: CPH (CPH)
- API Version: v1
- Request: `POST 01 /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    path    Specifies the resource type.
    
    **cph-server**: cloud phone server
  --action
    required    string    body    Operation.
    - **delete**: Delete tags.
  --tags.[N].key
    required    string    body    Specifies the tag key.
    
    - A key can contain a maximum of 127 Unicode characters.
    - A key cannot be left blank, start or end with a space, nor start with **_sys_**. A key can contain letters, digits, spaces, and special characters _.:=+-@ of any language.
  --tags.[N].value
    required    string    body    Specifies the list of tag values.
    
    - Each tag value can contain a maximum of 255 Unicode characters.
    - A tag value cannot be left blank nor start or end with a space. It can contain letters, digits, spaces, and special characters _.:=+-@.
```

## Examples

1. Run `hcloud CPH BatchDeleteTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH BatchDeleteTags --skeleton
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
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud CPH BatchDeleteTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
