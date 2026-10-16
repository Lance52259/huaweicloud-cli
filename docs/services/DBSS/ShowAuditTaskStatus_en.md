# ShowAuditTaskStatus

Obtaining the Status of the Tenant Audit Information Summary Task

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v3/{{project_id}}/audit/summary/{{busi_type}}/task-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --busi_type
    required    string    path    **Definition**:
    Service type.
    **Constraints**:
    N/A
    **Value range**:
      - audit: audit instance
      - risk
    **Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS ShowAuditTaskStatus --cli-profile=profileName --project_id=value --busi_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  begin_time
    integer    Start time
  busi_type
    string    Service type
    - audit
    - risk
  completed_num
    integer    Counted instances
  end_time
    integer    End time
  id
    integer    Task ID
  project_id
    string    Project ID
  query_begin_time
    integer    Query condition: start time
  query_end_time
    integer    Query condition: end time
  task_status
    string    Task status. The options are as follows:
    - 0: ready
    -1: running
    - 2: success
    - 3: failed
  task_switch
    string    Specifies the task switch.
  total_num
    integer    Total Instances
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": 1753427737077,
  "busi_type": "risk",
  "completed_num": 10,
  "end_time": 1753427757803,
  "id": 32,
  "project_id": "b9351f98c724428794ba7d105fa3558d",
  "query_begin_time": 1752974753000,
  "query_end_time": 1753427733000,
  "task_status": "2",
  "task_switch": "off",
  "total_num": 10
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
