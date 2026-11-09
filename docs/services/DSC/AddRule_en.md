# AddRule

This API is used to create a sensitive data scanning rule using the parameters such as rule name, rule type, risk level, and minimum number of matching times.

- Service: DSC (DSC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/sdg/server/scan/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --category
    required    string    body    Rule type, which can be built-in rule (BUILT_IN) or self-built rule (BUILT_SELF).
  --logic_operator
    required    string    body    Logical operators: "AND", "OR", and "REGEX".
  --min_match
    required    integer    body    Minimum matching times
  --risk_level
    required    integer    body    Risk level
  --rule_content
    required    string    body    Rule content
  --rule_name
    required    string    body    Rule name
  --rule_type
    required    string    body    Rule type, which can be keyword (KEYWORD), regular expression (REGEX), or natural language (NLP).
  --id
    optional    string    body    Rule ID
  --rule_desc
    optional    string    body    Rule description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DSC AddRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DSC AddRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "BUILT_IN",
    "id": "string",
    "logic_operator": "string",
    "min_match": 0,
    "risk_level": 0,
    "rule_content": "string",
    "rule_desc": "string",
    "rule_name": "string",
    "rule_type": "KEYWORD"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DSC AddRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  msg
    string    Returned message
  status
    string    Return status, for example, '200', '400'.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "xxxx",
  "status": "RESPONSE_SUCCESS"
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
