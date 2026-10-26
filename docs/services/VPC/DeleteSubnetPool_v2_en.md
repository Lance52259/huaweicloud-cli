# DeleteSubnetPool

This API is used to delete a subnet pool.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/subnetpools/{{subnetpool_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
