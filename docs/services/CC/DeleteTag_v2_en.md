# DeleteTag

This API is used to delete a resource tag. This API is a historical API. You are advised to use the APIs described in "Deleting a Tag from a Cloud Connection" and "Deleting a Tag from a Bandwidth Package".

- Service: CC (CC)
- API Version: v2
- Request: `DELETE /v3/{{domain_id}}/ccaas/{{resource_type}}/{{resource_id}}/tags/{{tag_key}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type.
    
    - **cloud-connection**: cloud connection
    - **bandwidth-package**: bandwidth package
  --tag_key
    required    string    path    Key of the tag to be deleted.
```

## Examples

1. Run `hcloud CC DeleteTag/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DeleteTag/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "tag_key": "value"
  }
}
```

```bash
hcloud CC DeleteTag/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
