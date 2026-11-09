# UpdateSecurityDataClassificationRule

Updating the data classification rule by id

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/security/data-classification/rule/{{id}}`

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
    required    string    path    rule id
  --name
    required    string    body    rule name
  --rule_type
    required    string    body    rule type
  --secrecy_level_id
    required    string    body    secrecy level id
  --builtin_rule_id
    optional    string    body    builtin rule id
  --category_id
    optional    string    body    data category id
  --column_expression
    optional    string    body    column expression
  --commit_expression
    optional    string    body    commit expression
  --content_expression
    optional    string    body    content expression
  --description
    optional    string    body    rule description
  --method
    optional    string    body    rule method
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio UpdateSecurityDataClassificationRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateSecurityDataClassificationRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "builtin_rule_id": "string",
    "category_id": "string",
    "column_expression": "string",
    "commit_expression": "string",
    "content_expression": "string",
    "description": "string",
    "method": "REGULAR",
    "name": "string",
    "rule_type": "CUSTOM",
    "secrecy_level_id": "string"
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
hcloud DataArtsStudio UpdateSecurityDataClassificationRule --cli-profile=profileName --cli-jsonInput=request.json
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
  "guid": null,
  "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
  "match_type": null,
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
