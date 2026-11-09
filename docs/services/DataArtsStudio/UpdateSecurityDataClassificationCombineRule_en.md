# UpdateSecurityDataClassificationCombineRule

This API is used to modify a combined identification rule.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/data-classification/rule/combine/{{id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --id
    required    string    path    Identification rule ID
  --combine_expression
    required    string    body    Condition expression
  --name
    required    string    body    Rule name
  --secrecy_level_id
    required    string    body    Security level ID
  --single_expressions.[N].algorithm_type
    required    string    body    Algorithm type, which can be **REGEX**, **REGEX_INSENSITIVE**, **GROOVY**, **LENGTH_EQ**, **LENGTH_GT**, **LENGTH_LT**, or **BUILTIN**
  --single_expressions.[N].expression
    required    string    body    expression
  --single_expressions.[N].match_type
    required    string    body    Matching type, which can be **CONTENT**, **COLUMN**, **COMMIT**, **TABLE_NAME**, **TABLE_COMMENT**, or **DATABASE_NAME**
  --single_expressions.[N].rule_code
    required    string    body    Rule No., in uppercase letters
  --category_id
    optional    string    body    Classification ID
  --description
    optional    string    body    Rule description
  --enable
    optional    boolean    body    Enabling status
  --single_expressions.[N].builtin_rule_id
    optional    string    body    Built-in rule ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateSecurityDataClassificationCombineRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateSecurityDataClassificationCombineRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category_id": "string",
    "combine_expression": "string",
    "description": "string",
    "enable": true,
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
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio UpdateSecurityDataClassificationCombineRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  uuid
    string    rule id
  rule_type
    string    rule type
  secrecy_level
    string    secrecy level
  secrecy_level_num
    integer    secrecy level number
  name
    string    rule name
  guid
    string    guid
  enable
    boolean    indicating the enabled status of a rule
  method
    string    rule method, REGULAR, NONE, DEFAULT, COMBINE
  content_expression
    string    content expression
  column_expression
    string    column expression
  commit_expression
    string    commit expression
  combine_expression
    string    Condition expression
  project_id
    string    project id
  description
    string    rule description
  created_by
    string    creator
  created_at
    integer    create time
  updated_by
    string    updator
  updated_at
    integer    update timne
  builtin_rule_id
    string    builtin rule id
  category_id
    string    data category id
  instance_id
    string    instance id
  match_type
    string    match type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "builtin_rule_id": null,
  "category_id": "0cce38e7c28547828905ae9e4f10a4bf",
  "column_expression": null,
  "commit_expression": null,
  "content_expression": ".*",
  "created_at": 1698633124002,
  "created_by": "chenxiaoyu",
  "description": "",
  "enable": true,
  "groups": null,
  "guid": null,
  "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
  "method": "REGULAR",
  "name": "matchRules",
  "project_id": "0833a5737480d53b2f25c010dc1a7b88",
  "rule_type": "CUSTOM",
  "secrecy_level": "asd",
  "secrecy_level_num": 1,
  "updated_at": 1698633124002,
  "updated_by": "chenxiaoyu",
  "uuid": "8a94800e8b753a35018b7e6be6950023"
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
