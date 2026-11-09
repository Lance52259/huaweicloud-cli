# SetAuditLogPolicy

This API is used to set a policy for audit logs.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/audit-log-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --keep_days
    required    integer    body    **Definition**
    
    Number of days for storing audit logs. The value **0** indicates that SQL audit is disabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    0–732
    
    **Default Value**
    
    7
  --audit_types.[N]
    optional    array<string>    body    **Definition**
    
    Operation types recorded in audit logs, which are dynamic. If this parameter is left blank, all operation types will be recorded by default.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
  --reserve_audit_logs
    optional    boolean    body    **Definition**
    
    This parameter is only valid when SQL audit is disabled.
    - **true** (default value): Historical audit logs will be reserved for some time when SQL audit is disabled.
    - **false**: Historical audit logs will be deleted immediately when SQL audit is disabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    true|false
    
    **Default Value**
    
    true
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB SetAuditLogPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SetAuditLogPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "audit_types": [
      {}
    ],
    "keep_days": 0,
    "reserve_audit_logs": true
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
hcloud GaussDB SetAuditLogPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**
    
    Results of setting SQL audit.
    
    **Range**
    
    COMPLETED|FAILED
  job_id
    string    **Definition**
    
    Task flow ID.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94",
  "result": "COMPLETED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
