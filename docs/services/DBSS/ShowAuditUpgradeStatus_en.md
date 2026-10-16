# ShowAuditUpgradeStatus

Query whether a tenant's instance can be upgraded.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/upgrade/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DBSS ShowAuditUpgradeStatus --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  audit_upgrade_infos.[N].current_version
    string    Source Version
  audit_upgrade_infos.[N].instance_id
    string    Instance ID
  audit_upgrade_infos.[N].status
    integer    Alarm status.
    - 0: being upgraded
    - 1: The upgrade is not performed when the conditions are met.
    - 2: The upgrade conditions are not met.
  audit_upgrade_infos.[N].steps.[N].msg
    string    Message
  audit_upgrade_infos.[N].steps.[N].result_code
    string    Result code
  audit_upgrade_infos.[N].steps.[N].step_name
    string    Step name.
  audit_upgrade_infos.[N].steps.[N].time
    string    Upgrade time
  audit_upgrade_infos.[N].total
    integer    Capacity
  audit_upgrade_infos.[N].upgrade_version
    string    Upgrade version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_upgrade_infos": [
    {
      "current_version": "25.07.21.163957",
      "instance_id": "5ac5856d-5c40-431d-98cc-1501eb7d8e11",
      "status": 2,
      "total": 1
    }
  ]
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
