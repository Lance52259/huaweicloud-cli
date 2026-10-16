# ListPermissionCheckResult

This API is used to query permission check results. It can be called only when the value of permission_check_status is SUCCESS or FAILED.

- Service: UGO (UGO)
- API Version: v1
- Request: `GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/permission-result`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --migration_project_id
    required    string    path    Migration project ID.
  --limit
    optional    integer    query    Number of items displayed per page.
  --offset
    optional    integer    query    Offset of the pagination query.
```

## Examples

```bash
hcloud UGO ListPermissionCheckResult --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of permission check items.
  passed_permission_items.[N].permission_type
    string    Permission type.
  passed_permission_items.[N].schema_name
    string    Schema name.
  passed_permission_items.[N].description
    string    Permission description.
  passed_permission_items.[N].status
    string    Whether the item passed the permission check.
  passed_permission_items.[N].failed_reason
    string    Failure cause.
  passed_permission_items.[N].failed_detail
    string    Failure details.
  passed_permission_items.[N].suggest_solution.[N]
    array<string>    Handling suggestions.
  alarm_permission_items.[N].permission_type
    string    Permission type.
  alarm_permission_items.[N].schema_name
    string    Schema name.
  alarm_permission_items.[N].description
    string    Permission description.
  alarm_permission_items.[N].status
    string    Whether the item passed the permission check.
  alarm_permission_items.[N].failed_reason
    string    Failure cause.
  alarm_permission_items.[N].failed_detail
    string    Failure details.
  alarm_permission_items.[N].suggest_solution.[N]
    array<string>    Handling suggestions.
  failed_permission_items.[N].permission_type
    string    Permission type.
  failed_permission_items.[N].schema_name
    string    Schema name.
  failed_permission_items.[N].description
    string    Permission description.
  failed_permission_items.[N].status
    string    Whether the item passed the permission check.
  failed_permission_items.[N].failed_reason
    string    Failure cause.
  failed_permission_items.[N].failed_detail
    string    Failure details.
  failed_permission_items.[N].suggest_solution.[N]
    array<string>    Handling suggestions.
  passed_count
    integer    Number of items that passed the permission check.
  alarm_count
    integer    Number of items for which alarms were generated.
  failed_count
    integer    Number of items that failed the permission check.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_count": 3,
  "alarm_permission_items": [
    {
      "description": "Permission to Create/Drop MATERIALIZED_VIEW",
      "failed_detail": "User does not have the permission to Create/Drop/Alter TABLE",
      "failed_reason": "Permission not found.",
      "permission_type": "MATERIALIZED_VIEW Create Permission",
      "schema_name": "SYNTAX_MIG_SCHEMA",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Create/Drop/Alter Privilege, for example:- GRANT CREATE, DROP, ALTER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    },
    {
      "description": "Check whether user has the super user privilege",
      "failed_detail": "User does not have Super User privilege",
      "failed_reason": "Permission not found.",
      "permission_type": "SUPERUSER Privilege",
      "schema_name": "",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Super User Privilege, for example:- GRANT SUPER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    }
  ],
  "passed_count": 116,
  "passed_permission_items": [
    {
      "description": "Permission to Create/Drop MATERIALIZED_VIEW",
      "failed_detail": "User does not have the permission to Create/Drop/Alter TABLE",
      "failed_reason": "Permission not found.",
      "permission_type": "MATERIALIZED_VIEW Create Permission",
      "schema_name": "SYNTAX_MIG_SCHEMA",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Create/Drop/Alter Privilege, for example:- GRANT CREATE, DROP, ALTER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    },
    {
      "description": "Check whether user has the super user privilege",
      "failed_detail": "User does not have Super User privilege",
      "failed_reason": "Permission not found.",
      "permission_type": "SUPERUSER Privilege",
      "schema_name": "",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Super User Privilege, for example:- GRANT SUPER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    }
  ],
  "total_count": 119
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
