# UpdateCheckitem

This API is used to update a check item.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/{{checkitem_id}}`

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
  --checkitem_id
    required    string    path    Check item UUID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --cloud_server
    required    string    body    Cloud service to which the check item belongs.
  --description
    required    string    body    Check item description.
  --level
    required    string    body    Check item severity.
    **informational**: informational
    **low**: low risk
    **medium**: medium risk
    **high**: high risk
    **fatal**: fatal
  --method
    required    integer    body    Check method of the check item.
    **0**: automatic
    **3**: playbook workflows.
  --name
    required    string    body    Check item name.
  --aggregation_handle_status
    optional    string    body    Check item result aggregation status.
  --audit_procedure
    optional    string    body    Check process of the check item.
  --impact
    optional    string    body    Impact of the check item.
  --source
    optional    integer    body    Source of the check item.
    **0**: default
    **2**: workflows and playbooks
  --spec_checkitem_list.[N].checkitem_uuid
    optional    string    body    Check item UUID.
  --spec_checkitem_list.[N].create_time
    optional    string    body    Compliance pack creation timestamp.
  --spec_checkitem_list.[N].language
    optional    string    body    Compliance pack language environment.
  --spec_checkitem_list.[N].name
    optional    string    body    Compliance pack name.
  --spec_checkitem_list.[N].remove_time
    optional    string    body    Compliance pack deletion timestamp.
  --spec_checkitem_list.[N].specification_uuid
    optional    string    body    Compliance pack UUID.
  --spec_checkitem_list.[N].uuid
    optional    string    body    uuid
  --uuid
    optional    string    body    Check item ID.
  --workflow_id
    optional    string    body    **Definition**
    Workflow ID.
    **Constraints**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdateCheckitem/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCheckitem/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aggregation_handle_status": "string",
    "audit_procedure": "string",
    "cloud_server": "cloudservices",
    "description": "Test check item.",
    "impact": "string",
    "level": "medium",
    "method": 0,
    "name": "Test a check item.",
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
    "workflow_id": "string"
  },
  "path": {
    "checkitem_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdateCheckitem/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SecMaster.00000000",
  "message": "Success."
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
