# CreateResourceTag

This API is used to add a tag to a resource.

- A resource can have up to 10 tags.
- This API is idempotent.
- If a tag has the same key as an existing tag, the tag will be created and overwrite the existing one.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags`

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
    required    string    path    Specifies the Direct Connect resource type.
    
    - **dc-directconnect**: connection
    - **dc-vgw**: virtual gateway
    - **dc-vif**: virtual interface
  --tag.key
    required    string    body    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --tag.value
    optional    string    body    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
```

## Examples

1. Run `hcloud DC CreateResourceTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateResourceTag --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tag": {
      "key": "value",
      "value": "value"
    }
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DC CreateResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
