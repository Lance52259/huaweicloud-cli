# ListRuleDetails

This API is used to list rules in the rules engine.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/configuration/domains/{{domain_name}}/rules`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud CDN ListRuleDetails/v2 --cli-profile=profileName --domain_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "conditions": {
        "match": {
          "criteria": [
            {
              "case_sensitive": false,
              "match_pattern": [
                "HTTP"
              ],
              "match_target_name": "example",
              "match_target_type": "scheme",
              "match_type": "contains",
              "negate": false
            }
          ],
          "logic": "and"
        }
      },
      "name": "example",
      "priority": 1,
      "rule_id": "example***********************id",
      "status": "on"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
