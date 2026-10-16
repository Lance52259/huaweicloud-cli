# DeleteSubnetPool

This API is used to delete a subnet pool.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/subnetpools/{{subnetpool_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --subnetpool_id
    required    string    path    ID of the subnet pool to be deleted.
    The value must be in standard UUID format.
    Constraints: N/A
    Default value: N/A
    Permission: N/A
```

## Examples

```bash
hcloud VPC DeleteSubnetPool/v2 --cli-profile=profileName --subnetpool_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
