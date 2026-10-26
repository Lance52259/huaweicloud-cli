# DeleteRuleNew

This API is used to delete a rule from the rules engine.

- Service: CDN (CDN)
- API Version: v2
- Request: `DELETE /v1.0/cdn/configuration/domains/{{domain_name}}/rules/{{rule_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_name
    required    string    path    **Definition**
    Acceleration domain name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rule_id
    required    string    path    **Definition**
    Rule ID, which can be obtained by calling the API for listing rules in the rules engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud CDN DeleteRuleNew/v2 --cli-profile=profileName --domain_name=value --rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
