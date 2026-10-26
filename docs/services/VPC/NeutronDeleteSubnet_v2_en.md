# NeutronDeleteSubnet

This API is used to delete a subnet.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/subnets/{{subnet_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --subnet_id
    required    string    path    Subnet ID
```

## Examples

```bash
hcloud VPC NeutronDeleteSubnet/v2 --cli-profile=profileName --subnet_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
