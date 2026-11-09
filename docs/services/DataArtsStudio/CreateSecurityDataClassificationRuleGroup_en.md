# CreateSecurityDataClassificationRuleGroup

This API is used to create a rule group.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v1/{{project_id}}/security/data-classification/rule/group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --name
    required    string    body    Rule name
  --rule_ids.[N]
    required    array<string>    body    Rule IDs
  --create_rules.[N].category_id
    optional    string    body    Classification ID
  --create_rules.[N].combine_expression
    optional    string    body    Condition expression
  --create_rules.[N].description
    optional    string    body    Rule description
  --create_rules.[N].enable
    optional    boolean    body    Enabling status
  --create_rules.[N].method
    optional    string    body    Rule method, which is **COMBINE**
  --create_rules.[N].name
    optional    string    body    Rule name
  --create_rules.[N].secrecy_level_id
    optional    string    body    Security level ID
  --create_rules.[N].single_expressions.[N].algorithm_type
    optional    string    body    Algorithm type, which can be **REGEX**, **REGEX_INSENSITIVE**, **GROOVY**, **LENGTH_EQ**, **LENGTH_GT**, **LENGTH_LT**, or **BUILTIN**
  --create_rules.[N].single_expressions.[N].builtin_rule_id
    optional    string    body    Built-in rule ID
  --create_rules.[N].single_expressions.[N].expression
    optional    string    body    expression
  --create_rules.[N].single_expressions.[N].match_type
    optional    string    body    Matching type, which can be **CONTENT**, **COLUMN**, **COMMIT**, **TABLE_NAME**, **TABLE_COMMENT**, or **DATABASE_NAME**
  --create_rules.[N].single_expressions.[N].rule_code
    optional    string    body    Rule No., in uppercase letters
  --description
    optional    string    body    Rule group description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_rules": [
      {
        "category_id": "string",
        "combine_expression": "string",
        "description": "string",
        "enable": true,
        "method": "COMBINE",
        "name": "string",
        "secrecy_level_id": "string",
        "single_expressions": [
          {
            "algorithm_type": "REGEX",
            "builtin_rule_id": "string",
            "expression": "string",
            "match_type": "CONTENT",
            "rule_code": "string"
          }
        ]
      }
    ],
    "description": "string",
    "name": "string",
    "rule_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateSecurityDataClassificationRuleGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  uuid
    string    rule group id
  name
    string    rule group name
  rules.[N].uuid
    string    rule id
  rules.[N].rule_type
    string    rule type
  rules.[N].secrecy_level
    string    secrecy level
  rules.[N].secrecy_level_num
    integer    secrecy level number
  rules.[N].name
    string    rule name
  rules.[N].guid
    string    guid
  rules.[N].enable
    boolean    indicating the enabled status of a rule
  rules.[N].method
    string    rule method, REGULAR, NONE, DEFAULT, COMBINE
  rules.[N].content_expression
    string    content expression
  rules.[N].column_expression
    string    column expression
  rules.[N].commit_expression
    string    commit expression
  rules.[N].combine_expression
    string    Condition expression
  rules.[N].project_id
    string    project id
  rules.[N].description
    string    rule description
  rules.[N].created_by
    string    creator
  rules.[N].created_at
    integer    create time
  rules.[N].updated_by
    string    updator
  rules.[N].updated_at
    integer    update timne
  rules.[N].builtin_rule_id
    string    builtin rule id
  rules.[N].category_id
    string    data category id
  rules.[N].instance_id
    string    instance id
  rules.[N].match_type
    string    match type
  description
    string    rule group description
  created_by
    string    creator
  created_at
    integer    create time
  updated_by
    string    updator
  updated_at
    integer    update time
  project_id
    string    project id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": 1697600262611,
  "created_by": "ei_dayu_test_01",
  "description": "test",
  "name": "test_rule_group",
  "project_id": "0833a5737480d512fa51w010dc1a7b88",
  "rules": null,
  "updated_at": 1697600262611,
  "updated_by": "ei_dayu_test_01",
  "uuid": "8a125fdsesa0b421012saed35c770004"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
