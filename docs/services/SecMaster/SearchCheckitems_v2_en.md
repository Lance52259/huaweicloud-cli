# SearchCheckitems

This API is used to query the check item list.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    Language. Reference value: **zh-cn** or **en-us**.
    **Constraints**
    N/A
    **Range**
    **zh-cn**: Chinese environment
    **en-us**: English environment
    **Default Value**
    N/A
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --catalog_uuid
    optional    string    body    Directory ID of the check item.
  --compliance_package_id
    optional    string    body    Compliance pack ID of the check item.
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    Expression content.
  --condition.conditions.[N].name
    optional    string    body    Expression name.
  --condition.logics.[N]
    optional    array<string>    body    Expression name.
  --limit
    optional    integer    body    Page size.
  --name
    optional    string    body    Filter by check item name.
  --offset
    optional    integer    body    Offset. The records after this offset will be queried.
  --order
    optional    string    body    Descending or ascending order.
    **DESC**: descending order
    **ASC**: ascending order
  --query_mode
    optional    string    body    Filter field.
  --severity
    optional    string    body    Filter by check item severity.
    - **Fatal**: fatal
    - **High**: high-risk
    - **Medium**: medium-risk
    - **Low**: low-risk
    - **Tips**: Tips
  --sort_by
    optional    string    body    Sorting keyword.
  --source_list.[N]
    optional    array<integer>    body    Filter by check item execution method. **0**: Kotlin; **2**: playbook workflow; **3**: manual; **4**: host access
  --suggestion
    optional    string    body    Filter by check item suggestion.
  --type
    optional    integer    body    Check item type.
    **0**: built-in
    **1**: custom
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster SearchCheckitems/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster SearchCheckitems/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "catalog_uuid": "909494e3-558e-46b6-a9eb-07a8e18ca621",
    "compliance_package_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "limit": 10,
    "name": "Enable Transparent Data Encryption (TDE).",
    "offset": 0,
    "order": "DESC",
    "query_mode": "CheckResult",
    "severity": "High",
    "sort_by": "last_observed_time",
    "source_list": [
      {}
    ],
    "suggestion": "Deploying SQL Server instances across different AZs can improve the disaster recovery capability.",
    "type": 0
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster SearchCheckitems/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  builtin_checkitem_num
    number    Number of built-in check items.
  checkitem_num
    number    Total number of check items.
  customized_checkitem_num
    number    Number of custom check items.
  count
    number    Total number of check items.
  checkitems.[N].uuid
    string    Check item ID.
  checkitems.[N].aggregation_handle_status
    string    Check item result aggregation status.
  checkitems.[N].audit_procedure
    string    Check process of the check item.
  checkitems.[N].impact
    string    Impact of the check item.
  checkitems.[N].cloud_server
    string    Cloud service to which the check item belongs.
  checkitems.[N].description
    string    Check item description.
  checkitems.[N].level
    string    Check item severity.
    **informational**: informational
    **low**: low risk
    **medium**: medium risk
    **high**: high risk
    **fatal**: fatal
  checkitems.[N].method
    integer    Check method of the check item.
    **0**: automatic
    **3**: playbook workflows.
  checkitems.[N].name
    string    Check item name.
  checkitems.[N].source
    integer    Source of the check item.
    **0**: default
    **2**: workflows and playbooks
  checkitems.[N].workflow_id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  checkitems.[N].spec_checkitem_list.[N].checkitem_uuid
    string    Check item UUID.
  checkitems.[N].spec_checkitem_list.[N].create_time
    string    Compliance pack creation timestamp.
  checkitems.[N].spec_checkitem_list.[N].language
    string    Compliance pack language environment.
  checkitems.[N].spec_checkitem_list.[N].name
    string    Compliance pack name.
  checkitems.[N].spec_checkitem_list.[N].remove_time
    string    Compliance pack deletion timestamp.
  checkitems.[N].spec_checkitem_list.[N].specification_uuid
    string    Compliance pack UUID.
  checkitems.[N].spec_checkitem_list.[N].uuid
    string    uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "builtin_checkitem_num": 10,
  "checkitem_num": 10,
  "checkitems": [
    {
      "aggregation_handle_status": "string",
      "audit_procedure": "string",
      "cloud_server": "cloudservices",
      "description": "test checkitem",
      "impact": "string",
      "level": "medium",
      "method": 0,
      "name": "test checkitem",
      "source": 2,
      "spec_checkitem_list": [
        {
          "checkitem_uuid": "string",
          "create_time": "string",
          "language": "string",
          "name": "string",
          "remove_time": "string",
          "specification_uuid": "string",
          "uuid": "string"
        }
      ],
      "uuid": "string",
      "workflow_id": "stringstringstringstringstringst"
    }
  ],
  "count": 10,
  "customized_checkitem_num": 10
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.00040006",
  "error_msg": "Invalid request parameters"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.90010015",
  "error_msg": "Unauthorized request"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.00040011",
  "error_msg": "Internal system error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
