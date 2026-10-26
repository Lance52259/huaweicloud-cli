# SetAuditlogPolicy

This API is used to set a policy for SQL audit logs.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --keep_days
    required    integer    body    Number of days for storing audit logs. The value ranges from 0 to 732. **0**: indicates that SQL audit is disabled.
  --audit_types.[N]
    optional    array<string>    body    Operation type of the audit record, which is a dynamic range. If this parameter is left blank, no operation type is filtered.This parameter is only available for RDS for MySQL DB instances.
  --databases.[N]
    optional    array<string>    body    This parameter is only valid when the audit log policy is enabled. The content specifies the database name where the pg_audit plugin needs to be automatically installed when the audit log is enabled. An empty value indicates that the plugin will not be automatically installed. This parameter is only applicable to RDS for PostgreSQL instances.
  --reserve_auditlogs
    optional    boolean    body    This parameter is valid only when SQL audit is disabled.
     
     - **true** (default value): indicates that historical audit logs will be reserved for some time when SQL audit is disabled.
     - **false**: indicates that historical audit logs will be deleted immediately when SQL audit is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetAuditlogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetAuditlogPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "audit_types": [
      {}
    ],
    "databases": [
      {}
    ],
    "keep_days": 1,
    "reserve_auditlogs": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "COMPLETED"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
