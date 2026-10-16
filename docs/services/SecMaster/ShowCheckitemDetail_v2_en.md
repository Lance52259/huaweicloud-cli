# ShowCheckitemDetail

This API is used to query check item details.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/sa/baseline/checkitems/{{checkitem_id}}`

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
```

## Examples

```bash
hcloud SecMaster ShowCheckitemDetail/v2 --cli-profile=profileName --project_id=value --X-Language=value --checkitem_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  uuid
    string    Check item ID.
  aggregation_handle_status
    string    Check item result aggregation status.
  audit_procedure
    string    Check process of the check item.
  impact
    string    Impact of the check item.
  cloud_server
    string    Cloud service to which the check item belongs.
  description
    string    Check item description.
  level
    string    Check item severity.
    **informational**: informational
    **low**: low risk
    **medium**: medium risk
    **high**: high risk
    **fatal**: fatal
  method
    integer    Check method of the check item.
    **0**: automatic
    **3**: playbook workflows.
  name
    string    Check item name.
  source
    integer    Source of the check item.
    **0**: default
    **2**: workflows and playbooks
  workflow_id
    string    **Definition**
    Workflow ID.
    **Constraints**
    N/A
  spec_checkitem_list.[N].checkitem_uuid
    string    Check item UUID.
  spec_checkitem_list.[N].create_time
    string    Compliance pack creation timestamp.
  spec_checkitem_list.[N].language
    string    Compliance pack language environment.
  spec_checkitem_list.[N].name
    string    Compliance pack name.
  spec_checkitem_list.[N].remove_time
    string    Compliance pack deletion timestamp.
  spec_checkitem_list.[N].specification_uuid
    string    Compliance pack UUID.
  spec_checkitem_list.[N].uuid
    string    uuid
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aggregation_handle_status": "string",
  "audit_procedure": "string",
  "cloud_server": "cloudservices",
  "description": "test search",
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
