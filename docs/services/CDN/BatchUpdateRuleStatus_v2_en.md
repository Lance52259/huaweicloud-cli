# BatchUpdateRuleStatus

This API is used to update the status and priority of rules in batches.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/batch-update`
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
  --rules.[N].rule_id
    required    string    body    **Definition**
    Rule ID, which can be obtained by calling the API for listing rules in the rules engine.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --rules.[N].priority
    optional    integer    body    **Definition**
    Rule priority. A larger value indicates a higher priority.
    **Constraints**
    The priority of a rule must be unique.
    **Range**
    1 to 100.
    **Default Value**
    N/A
  --rules.[N].status
    optional    string    body    **Definition**
    Whether the rule is enabled.
    **Constraints**
    N/A
    **Range**
    - on: enabled.
    - off: disabled.
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud CDN BatchUpdateRuleStatus/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "rules": [
      {
        "priority": 1,
        "rule_id": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
