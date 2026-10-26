# ListSecurityApprovals

This API is used to obtain the service ticket list.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/openapi/permission-approve/approvals`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --application_end_time
    optional    integer    query    Application end time
  --application_start_time
    optional    integer    query    Application start time
  --approval_id
    optional    string    query    Service ticket ID
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
  --order_by
    optional    string    query    Sorting parameter, which can be **START_TIME** or **END_TIME**
  --order_by_desc
    optional    boolean    query    Ascending or descending order
  --proposer_name
    optional    string    query    Applicant name
  --status_list
    optional    array<integer>    query    Service ticket status
  --workspace_id
    optional    string    query    Workspace ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecurityApprovals --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecurityApprovals --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "application_end_time": 1,
    "application_start_time": 1,
    "approval_id": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "order_by_desc": true,
    "proposer_name": "value",
    "status_list": [
      "value1"
    ],
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecurityApprovals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  approvals.[N].approval_dispatch_error_msg
    string    Review dispatch error message
  approvals.[N].approval_dispatch_status
    string    Review dispatch status, which can be **0** (successful), **1** (failed), or null (non-SMN node)
  approvals.[N].approval_type
    string    Application type. The value is **DATA_PERMISSION**.
  approvals.[N].approve_reason
    string    Application reason
  approvals.[N].current_node_id
    string    Review node ID
  approvals.[N].current_node_name
    string    Reviewer
  approvals.[N].current_node_type
    string    Reviewer type
  approvals.[N].detail.cluster_id
    string    Cluster ID
  approvals.[N].detail.cluster_name
    string    Cluster name
  approvals.[N].detail.datasource_type
    string    Data source type
    - Hive
    - GaussDB(DWS)
    - [DLI](tag:nohcs)
  approvals.[N].detail.expire_time
    integer    Timeout duration
  approvals.[N].detail.permissions.[N].column_name
    string    Column name
  approvals.[N].detail.permissions.[N].database_name
    string    Database name
  approvals.[N].detail.permissions.[N].permission_action.[N]
    array<string>    Permission action. The value is **SELECT**.
  approvals.[N].detail.permissions.[N].permission_set_id
    string    ID of the workspace permission set to which the requested permissions belong
  approvals.[N].detail.permissions.[N].schema_name
    string    Schema name
  approvals.[N].detail.permissions.[N].secrecy_level_id
    string    Security level
  approvals.[N].detail.permissions.[N].table_name
    string    Table name
  approvals.[N].detail.proposers.[N].id
    string    Applicant ID
  approvals.[N].detail.proposers.[N].name
    string    Applicant name
  approvals.[N].detail.proposers.[N].type
    string    Applicant type, which can be **USER**, **USER_GROUP**, **ROLE**, or **WORKSPACE_ACCOUNT**
  approvals.[N].end_time
    integer    Service ticket end time
  approvals.[N].expire_time
    integer    Expiration time
  approvals.[N].id
    string    Service ticket ID
  approvals.[N].instance_id
    string    Instance ID
  approvals.[N].permission_set_id
    string    ID of the permission set to which the reviewer belongs
  approvals.[N].project_id
    string    Project ID
  approvals.[N].proposer_id
    string    Applicant ID
  approvals.[N].proposer_name
    string    Applicant name
  approvals.[N].proposer_workspace_id
    string    ID of the workspace where the permission applicant is located
  approvals.[N].reason
    string    Rejection reason
  approvals.[N].start_time
    integer    Service ticket start time
  approvals.[N].status
    string    Service ticket status, which can be **WAITING_APPROVE**, **APPROVED**, **REJECT**, or **REVOKE**
  approvals.[N].workspace_id
    string    Workspace ID
  approvals.[N].workspace_name
    string    Workspace name
  total
    integer    Total number of rule groups
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approvals": [
    {
      "approval_dispatch_error_msg": null,
      "approval_dispatch_status": null,
      "approval_type": "DATA_PERMISSION",
      "approve_reason": "bb",
      "current_node_id": "workspace_manager_bbf34cc25ba740b2a44c5e45bc31457e",
      "current_node_name": "Workspace administrator",
      "current_node_type": "WORKSPACE_MANAGER",
      "detail": "string",
      "end_time": "null",
      "expire_time": "null",
      "id": "b14fe287108f4fec94cf27286466261c",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "permission_set_id": "e55b545a336b7ce6f660bb4ade8be108",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "proposer_id": "0833a573fe80d5401f6dc010a775569a",
      "proposer_name": "ei_dayu_y00321344_01",
      "proposer_workspace_id": "null",
      "reason": "null",
      "start_time": 1727253751000,
      "status": "WORKSPACE_MANAGER",
      "workspace_id": "bbf34cc25ba740b2a44c5e45bc31457e",
      "workspace_name": "xu_test"
    }
  ],
  "total": 0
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
