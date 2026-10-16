# DeleteVpcPeering

This API is used to delete a VPC peering connection.
A VPC peering connection can be deleted either by the local or peer tenant.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/vpc/peerings/{{peering_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --peering_id
    required    string    path    VPC peering connection ID
```

## Examples

```bash
hcloud VPC DeleteVpcPeering/v2 --cli-profile=profileName --peering_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
