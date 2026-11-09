# SetAuditlogPolicy

This API is used to set a policy for SQL audit logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/auditlog-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --keep_days
    required    integer    body    Specifies the number of days for storing audit logs. The value can be 0 or ranges from 7 to 732.
    - 0: indicates that SQL audit is disabled.
    - 7 to 732: indicates the retention days for audit logs after SQL audit is enabled.
  --audit_scope
    optional    string    body    This parameter is valid only when the audit log policy is enabled. If this parameter is left blank, all audit log policies are enabled by default. Specifies the audit scope. Enter the database or collection name. Use commas (,) to separate multiple databases or collections. If the name contains a comma (,), add a dollar sign ($) before the comma to distinguish it from the separators.
  --audit_types.[N]
    optional    array<string>    body    This parameter is valid only when the audit log policy is enabled. If this parameter is left blank, all audit log policies are enabled by default. Specifies the audit type. The value is insert, delete, update, or query.
  --reserve_auditlogs
    optional    string    body    This parameter is valid only when SQL audit is disabled.
    - true (default value): indicates that historical audit logs are retained when SQL audit is disabled.
    - false: indicates that existing historical audit logs are deleted when SQL audit is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS SetAuditlogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS SetAuditlogPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "audit_scope": "string",
    "audit_types": [
      {}
    ],
    "keep_days": 0,
    "reserve_auditlogs": "string"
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
hcloud DDS SetAuditlogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
