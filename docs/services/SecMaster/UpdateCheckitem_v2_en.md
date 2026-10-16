# UpdateCheckitem

This API is used to update a check item.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/{{checkitem_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SecMaster UpdateCheckitem/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdateCheckitem/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "aggregation_handle_status": "value",
    "audit_procedure": "value",
    "cloud_server": "value",
    "description": "value",
    "impact": "value",
    "level": "value",
    "method": 1,
    "name": "value",
    "source": 1,
    "spec_checkitem_list": [
      {
        "checkitem_uuid": "value",
        "create_time": "value",
        "language": "value",
        "name": "value",
        "remove_time": "value",
        "specification_uuid": "value",
        "uuid": "value"
      }
    ],
    "uuid": "value",
    "workflow_id": "value"
  },
  "path": {
    "checkitem_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster UpdateCheckitem/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
