# DeleteAddressGroup

This API is used to delete an IP address group. Before deleting an IP address group, ensure that no resource is using this group.

- Service: VPC (VPC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/vpc/address-groups/{{address_group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address_group_id
    required    string    path    IP address group ID, which uniquely identifies the IP address group.
```

## Examples

```bash
hcloud VPC DeleteAddressGroup/v3 --cli-profile=profileName --project_id=value --address_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
