# BatchUpdateRuleStatus

This API is used to update the status and priority of rules in batches.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/batch-update`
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
    1 to 1000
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN BatchUpdateRuleStatus/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "rules": [
      {
        "priority": 0,
        "rule_id": "string",
        "status": "string"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN BatchUpdateRuleStatus/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
