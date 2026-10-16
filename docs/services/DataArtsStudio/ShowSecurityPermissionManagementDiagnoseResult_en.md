# ShowSecurityPermissionManagementDiagnoseResult

This API is used to query the diagnosis result of the data permission control module.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/diagnose/permission-management`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
```

## Examples

```bash
hcloud DataArtsStudio ShowSecurityPermissionManagementDiagnoseResult --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Diagnosis task ID
  check_time
    integer    Last check time
  scanning
    boolean    Whether a diagnosis is in progress
  high_permission.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  high_permission.workspace_admin
    string    Workspace administrators
  high_permission.security_administrator
    string    Security administrators
  unreasonable_permission.result
    string    Diagnosis result.
    * NO_RISK
    * MEDIUM_RISK
    * HIGH_RISK
    * NOT_SCANNED
  unreasonable_permission.count
    integer    Number of risky permission control configurations
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_time": 1703488426000,
  "high_permission": {
    "result": "MEDIUM_RISK",
    "security_administrator": "user1,user2,user3",
    "workspace_admin": "user1,user2,user3"
  },
  "scanning": false,
  "task_id": "6f28400297cc4402adfb13ce7533f996",
  "unreasonable_permission": {
    "count": 7,
    "result": "MEDIUM_RISK"
  }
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
