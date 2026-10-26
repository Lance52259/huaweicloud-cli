# ShowAuditLog

This API is used to query platform audit logs.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/platform/audit-log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    integer    query    End time.
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --start_time
    optional    integer    query    Start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowAuditLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowAuditLog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of logs.
  audit_records.[N].id
    string    Log ID.
  audit_records.[N].tenant_id
    string    Tenant ID.
  audit_records.[N].cluster_id
    string    Cluster ID.
  audit_records.[N].cluster_type
    string    Cluster type.
  audit_records.[N].operation
    string    Operation.
  audit_records.[N].time
    integer    Time.
  audit_records.[N].status
    string    Operating status.
  audit_records.[N].failure_message
    string    Operation failure message.
  audit_records.[N].verification
    string    Operation verification information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_records": [
    {
      "cluster_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "cluster_type": "ENCRYPT_DECRYPT",
      "failure_message": "failure",
      "id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "operation": "create",
      "status": "ok",
      "tenant_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "time": 1702181694618,
      "verification": "ok"
    }
  ],
  "total": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
