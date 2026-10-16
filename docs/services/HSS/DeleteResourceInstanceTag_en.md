# DeleteResourceInstanceTag

This API is used to delete a tag from a resource.

- Service: HSS (HSS)
- API Version: v5
- Request: `DELETE /v5/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    **Definition**
    Tag key to be deleted.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    None
  --resource_id
    required    string    path    **Definition**
    Resource ID defined by TMS. When HSS calls the API, the resource ID is the quota ID.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 128 characters.
    **Default Value**
    None
  --resource_type
    required    string    path    **Definition**
    Resource type defined by TMS. When HSS calls the API, the resource type is **hss**.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 64 characters.
    **Default Value**
    hss
```

## Examples

```bash
hcloud HSS DeleteResourceInstanceTag --cli-profile=profileName --project_id=value --key=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
