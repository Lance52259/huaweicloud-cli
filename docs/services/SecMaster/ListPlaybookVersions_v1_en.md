# ListPlaybookVersions

This API is used to query the version list of a playbook.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/{{playbook_id}}/versions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --playbook_id
    required    string    path    Playbook ID.
  --workspace_id
    required    string    path    Workspace ID.
  --enabled
    optional    integer    query    Enable/Disable
  --limit
    optional    integer    query    The maximum number of records can be returned on each page for a pagination query. The value starts from 1.
  --offset
    optional    integer    query    Pagination query parameter. This parameter specifies the start position of the query result. The value starts from **0**.
  --status
    optional    string    query    Playbook version status. Options: **Editing**, **APPROVING**, **UNPASSED**, and **PUBLISHED**
  --version_type
    optional    integer    query    Version type. The options are as follows: **0**: Draft version. **1**: Formal version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListPlaybookVersions/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListPlaybookVersions/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "playbook_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "enabled": 1,
    "limit": 1,
    "offset": 1,
    "status": "value",
    "version_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListPlaybookVersions/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Error code.
  message
    string    Error message.
  size
    integer    Records on each page.
  page
    integer    Current page number.
  total
    integer    Total number.
  data.[N].id
    string    Playbook version ID.
  data.[N].description
    string    Description.
  data.[N].create_time
    string    Creation time.
  data.[N].update_time
    string    Update time.
  data.[N].project_id
    string    Project ID.
  data.[N].creator_id
    string    Creator ID.
  data.[N].modifier_id
    string    ID of the editor.
  data.[N].playbook_id
    string    Playbook ID.
  data.[N].version
    string    Version No.
  data.[N].enabled
    boolean    Whether to activate.
  data.[N].status
    string    Status. (**EDITING**: Being edited; **APPROVING**: Being reviewed; **UNPASSED**: Rejected; **PUBLISHED**: Approved)
  data.[N].action_strategy
    string    Execution policy. Currently, only asynchronous concurrent execution is supported. The corresponding value is **ASYNC**.
  data.[N].rule_enable
    boolean    Whether the filtering rule is enabled.
  data.[N].dataclass_id
    string    Data class ID.
  data.[N].trigger_type
    string    Trigger mode. **EVENT**: Triggered by incidents; **TIMER**: Triggered as scheduled.
  data.[N].dataobject_create
    boolean    Whether to trigger a playbook when a data object is created.
  data.[N].dataobject_update
    boolean    Whether to trigger a playbook when a data object is updated.
  data.[N].dataobject_delete
    boolean    Whether to trigger a playbook when a data object is deleted.
  data.[N].version_type
    integer    **Definition**
    Version type.
    - **0**: draft
    - **1**: released
    
    **Constraints**
    N/A
    **Range**
    - 0
    - 1
    
    **Default Value**
    0
  data.[N].rule_id
    string    Filter rule ID.
  data.[N].dataclass_name
    string    Data class name.
  data.[N].approve_name
    string    Reviewer.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 0,
  "data": [
    {
      "action_strategy": "sync",
      "approve_name": "string",
      "create_time": "2021-01-30T23:00:00Z+0800",
      "creator_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "dataclass_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "dataclass_name": "string",
      "dataobject_create": true,
      "dataobject_delete": true,
      "dataobject_update": true,
      "description": "This is a description.",
      "enabled": true,
      "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "modifier_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "playbook_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "rule_enable": true,
      "rule_id": "string",
      "status": "editing",
      "trigger_type": "event",
      "update_time": "2021-01-30T23:00:00Z+0800",
      "version": "v1.1.1",
      "version_type": 1
    }
  ],
  "message": "success",
  "page": 10,
  "size": 3,
  "total": 41
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
