# ListSecurityDataClassificationRuleGroups

Querying the data classification rule group list

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/data-classification/rule/group`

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
    optional    boolean    query    desc sorted order
  --limit
    optional    integer    query    limit
  --name
    optional    string    query    rule group name
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting order
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --skeleton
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
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityDataClassificationRuleGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  rule_groups.[N].uuid
    string    rule group id
  rule_groups.[N].name
    string    rule group name
  rule_groups.[N].rules.[N].uuid
    string    rule id
  rule_groups.[N].rules.[N].rule_type
    string    rule type
  rule_groups.[N].rules.[N].secrecy_level
    string    secrecy level
  rule_groups.[N].rules.[N].secrecy_level_num
    integer    secrecy level number
  rule_groups.[N].rules.[N].name
    string    rule name
  rule_groups.[N].rules.[N].guid
    string    guid
  rule_groups.[N].rules.[N].enable
    boolean    indicating the enabled status of a rule
  rule_groups.[N].rules.[N].method
    string    rule method, REGULAR, NONE, DEFAULT, COMBINE
  rule_groups.[N].rules.[N].content_expression
    string    content expression
  rule_groups.[N].rules.[N].column_expression
    string    column expression
  rule_groups.[N].rules.[N].commit_expression
    string    commit expression
  rule_groups.[N].rules.[N].combine_expression
    string    Condition expression
  rule_groups.[N].rules.[N].project_id
    string    project id
  rule_groups.[N].rules.[N].description
    string    rule description
  rule_groups.[N].rules.[N].created_by
    string    creator
  rule_groups.[N].rules.[N].created_at
    integer    create time
  rule_groups.[N].rules.[N].updated_by
    string    updator
  rule_groups.[N].rules.[N].updated_at
    integer    update timne
  rule_groups.[N].rules.[N].builtin_rule_id
    string    builtin rule id
  rule_groups.[N].rules.[N].category_id
    string    data category id
  rule_groups.[N].rules.[N].instance_id
    string    instance id
  rule_groups.[N].rules.[N].match_type
    string    match type
  rule_groups.[N].description
    string    rule group description
  rule_groups.[N].created_by
    string    creator
  rule_groups.[N].created_at
    integer    create time
  rule_groups.[N].updated_by
    string    updator
  rule_groups.[N].updated_at
    integer    update time
  rule_groups.[N].project_id
    string    project id
  total
    integer    total number of rule group list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rule_groups": [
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
