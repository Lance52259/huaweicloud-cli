# DeleteNatGatewayDnatRule

This API is used to delete a specified DNAT rule.

- Service: NAT (NAT)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/nat_gateways/{{nat_gateway_id}}/dnat_rules/{{dnat_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dnat_rule_id
    required    string    path    Specifies the DNAT rule ID.
  --nat_gateway_id
    required    string    path    Specifies the ID of the public NAT gateway.
```

## Examples

```bash
hcloud NAT DeleteNatGatewayDnatRule --cli-profile=profileName --project_id=value --dnat_rule_id=value --nat_gateway_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
