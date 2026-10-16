# ShowRules

This API is used to query the sensitive data scanning rule list. The total number of rules and the rule list are returned.

- Service: DSC (DSC)
- API Version: v1
- Request: `GET /v1/{{project_id}}/sdg/server/scan/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Page limit
  --offset
    optional    integer    query    Page number
```

## Examples

```bash
hcloud DSC ShowRules --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].category
    string    Rule type, which can be built-in rule (BUILT_IN) or self-built rule (BUILT_SELF).
  rules.[N].delete_allowed
    boolean    Whether deletion is allowed
  rules.[N].group_names
    string    Rule group
  rules.[N].id
    string    Rule ID
  rules.[N].logic_operator
    string    Logical operators: "AND", "OR", and "REGEX".
  rules.[N].min_match
    integer    Minimum matching times
  rules.[N].risk_level
    integer    Risk level
  rules.[N].rule_content
    string    Rule content
  rules.[N].rule_desc
    string    Rule description
  rules.[N].rule_name
    string    Rule name
  rules.[N].rule_type
    string    Rule type, which can be keyword (KEYWORD), regular expression (REGEX), or natural language (NLP).
  rules.[N].selected
    boolean    Whether the parameter is optional
  total
    integer    Total number of rules
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "category": "BUILT_SELF",
      "delete_allowed": true,
      "group_names": "xxxx",
      "id": "xxxxxxxxxxxx",
      "logic_operator": "AND",
      "min_match": 1,
      "risk_level": 1,
      "rule_content": "xxxx",
      "rule_desc": "xxxx",
      "rule_name": "xxxx",
      "rule_type": "KEYWORD",
      "selected": true
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "dsc.40000011",
  "error_msg": "Invalid parameter"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
