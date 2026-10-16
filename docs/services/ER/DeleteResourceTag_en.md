# DeleteResourceTag

This API is used to delete tags for resources of a specific type.

- Service: ER (ER)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Tag key
  --resource_id
    required    string    path    Resource ID
  --resource_type
    required    string    path    - instance: Enterprise router
    - route-table: Route table
    - vpc-attachment: VPC attachment
    - vgw-attachment: Virtual gateway attachment
    - peering-attachment: Peering connection attachment
    - vpn-attachment: VPN gateway attachment
    - attachments: All attachment types
```

## Examples

```bash
hcloud ER DeleteResourceTag --cli-profile=profileName --project_id=value --key=value --resource_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
