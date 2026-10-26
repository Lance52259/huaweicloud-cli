# ListSecurityDataClassificationRules

Querying the data classification rule list

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/data-classification/rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --creator
    optional    string    query    creator
  --desc
    optional    boolean    query    desc sorting order
  --enable
    optional    boolean    query    indicating the status of the rule is enabled
  --end_time
    optional    integer    query    end time
  --limit
    optional    integer    query    limit
  --name
    optional    string    query    rule name
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    sorting order
  --secrecy_level
    optional    string    query    secrecy level
  --start_time
    optional    integer    query    start time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityDataClassificationRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "creator": "value",
    "desc": true,
    "enable": true,
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "secrecy_level": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  content.[N].uuid
    string    rule id
  content.[N].rule_type
    string    rule type
  content.[N].secrecy_level
    string    secrecy level
  content.[N].secrecy_level_num
    integer    secrecy level number
  content.[N].name
    string    rule name
  content.[N].guid
    string    guid
  content.[N].enable
    boolean    indicating the enabled status of a rule
  content.[N].method
    string    rule method, REGULAR, NONE, DEFAULT, COMBINE
  content.[N].content_expression
    string    content expression
  content.[N].column_expression
    string    column expression
  content.[N].commit_expression
    string    commit expression
  content.[N].combine_expression
    string    Condition expression
  content.[N].project_id
    string    project id
  content.[N].description
    string    rule description
  content.[N].created_by
    string    creator
  content.[N].created_at
    integer    create time
  content.[N].updated_by
    string    updator
  content.[N].updated_at
    integer    update timne
  content.[N].builtin_rule_id
    string    builtin rule id
  content.[N].category_id
    string    data category id
  content.[N].instance_id
    string    instance id
  content.[N].match_type
    string    match type
  total
    integer    total number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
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
  ],
  "total": 1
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
