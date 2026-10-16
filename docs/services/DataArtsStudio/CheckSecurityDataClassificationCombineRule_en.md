# CheckSecurityDataClassificationCombineRule

This API is used to test a combined identification rule.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/data-classification/rule/check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --combine
    optional    boolean    body    Classification ID
  --combine_input_data.column_comment
    optional    string    body    Simulated column comment
  --combine_input_data.column_content
    optional    string    body    Simulated field content
  --combine_input_data.column_name
    optional    string    body    Simulated column name
  --combine_input_data.database_name
    optional    string    body    Simulated database name
  --combine_input_data.table_comment
    optional    string    body    Simulated table comment
  --combine_input_data.table_name
    optional    string    body    Simulated table name
  --expression
    optional    string    body    Condition expression
  --single_rule_check_list.[N].algorithm_type
    optional    string    body    Algorithm type, which can be **REGEX**, **REGEX_INSENSITIVE**, **GROOVY**, **LENGTH_EQ**, **LENGTH_GT**, **LENGTH_LT**, or **BUILTIN**
  --single_rule_check_list.[N].builtin_rule_id
    optional    string    body    Built-in rule ID
  --single_rule_check_list.[N].expression
    optional    string    body    expression
  --single_rule_check_list.[N].match_type
    optional    string    body    Matching type, which can be **CONTENT**, **COLUMN**, **COMMIT**, **TABLE_NAME**, **TABLE_COMMENT**, or **DATABASE_NAME**
  --single_rule_check_list.[N].rule_code
    optional    string    body    Rule No., in uppercase letters
```

## Examples

1. Run `hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "combine": true,
    "combine_input_data": {
      "column_comment": "value",
      "column_content": "value",
      "column_name": "value",
      "database_name": "value",
      "table_comment": "value",
      "table_name": "value"
    },
    "expression": "value",
    "single_rule_check_list": [
      {
        "algorithm_type": "value",
        "builtin_rule_id": "value",
        "expression": "value",
        "match_type": "value",
        "rule_code": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CheckSecurityDataClassificationCombineRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
