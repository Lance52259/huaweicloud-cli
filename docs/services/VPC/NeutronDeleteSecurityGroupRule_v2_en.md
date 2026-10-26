# NeutronDeleteSecurityGroupRule

This API is used to delete a security group rule.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/security-group-rules/{{security_group_rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --security_group_rule_id
    required    string    path    Security group rule ID
```

## Examples

```bash
hcloud VPC NeutronDeleteSecurityGroupRule/v2 --cli-profile=profileName --security_group_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
