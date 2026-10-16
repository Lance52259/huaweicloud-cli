# ListProjectTags

This API is used to query the tags of a resource type in a specific project. TMS uses this API to list tags created by a tenant to facilitate tag creation and resource filtering on the console.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/{{resource_type}}/tags`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the Direct Connect resource type.
    
    - **dc-directconnect**: connection
    - **dc-vgw**: virtual gateway
    - **dc-vif**: virtual interface
```

## Examples

```bash
hcloud DC ListProjectTags --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    {
      "key": "department",
      "value": "finance"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
