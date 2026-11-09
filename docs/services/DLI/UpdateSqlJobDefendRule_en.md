# UpdateSqlJobDefendRule

This API is used to update SQL job defend rule and intercept SQL statement that matches the rule.

- Service: DLI (DLI)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/sql-defend-rules/{{rule_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --rule_id
    required    string    path    Unique ID of defend rule.
  --category
    required    string    body    Rule Status Type
  --engine_rules
    required    object    body    Rule Details
  --rule_id
    required    string    body    Rule type
  --rule_name
    required    string    body    Rule name
  --queue_names.[N]
    optional    array<string>    body    Queue name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI UpdateSqlJobDefendRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateSqlJobDefendRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "static",
    "engine_rules": {
      "hint": 10
    },
    "queue_names": [
      {}
    ],
    "rule_id": "static_0001",
    "rule_name": "bigdata_queue"
  },
  "path": {
    "project_id": "value",
    "rule_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI UpdateSqlJobDefendRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "is_success": true,
  "message": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
