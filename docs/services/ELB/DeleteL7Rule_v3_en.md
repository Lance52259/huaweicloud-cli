# DeleteL7Rule

This API is used to delete a forwarding rule.

- Service: ELB (ELB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/elb/l7policies/{{l7policy_id}}/rules/{{l7rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --l7policy_id
    required    string    path    **Definition**: Specifies the forwarding policy ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --l7rule_id
    required    string    path    **Definition**: Specifies the forwarding rule ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

```bash
hcloud ELB DeleteL7Rule/v3 --cli-profile=profileName --project_id=value --l7policy_id=value --l7rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
