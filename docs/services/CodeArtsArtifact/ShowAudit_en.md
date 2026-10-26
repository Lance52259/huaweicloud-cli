# ShowAudit

Query audit logs about a repository or file

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/{{tenant_id}}/{{project_id}}/{{module}}/{{repo}}/audit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --module
    required    string    path    Module
  --repo
    required    string    path    Repository id
  --tenant_id
    required    string    path    Tenant id
  --instance_id
    optional    string    query    Instance id
  --page_num
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Page size
  --user_id
    optional    string    query    User id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsArtifact ShowAudit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsArtifact ShowAudit --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "module": "value",
    "project_id": "value",
    "repo": "value",
    "tenant_id": "value"
  },
  "query": {
    "instance_id": "value",
    "page_num": 1,
    "page_size": 1,
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsArtifact ShowAudit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.auditInfoList.[N].id
    string    **Definition**
    Operation ID.
    **Range**
    N/A. **id**
  result.auditInfoList.[N].module
    string    **Definition**
    Operation module.
    **Range**
    N/A.
  result.auditInfoList.[N].operation
    string    **Definition**
    Operation type.
    **Range**
    N/A.
  result.auditInfoList.[N].time
    string    **Definition**
    Operation time.
    **Range**
    N/A.
  result.auditInfoList.[N].info
    string    **Definition**
    Operation information.
    **Range**
    N/A.
  result.auditInfoList.[N].data
    string    **Definition**
    Operation data.
    **Range**
    N/A.
  result.auditInfoList.[N].reason
    string    **Definition**
    Cause.
    **Range**
    N/A.
  result.auditInfoList.[N].userAgent
    string    **Definition**
    Client type of the operator.
    **Range**
    N/A.
  result.auditInfoList.[N].operator
    string    **Definition**
    Operator.
    **Range**
    N/A.
  result.auditInfoList.[N].operatorNickName
    string    **Definition**
    Operator name.
    **Range**
    N/A.
  result.auditInfoList.[N].operatorTenantName
    string    **Definition**
    Tenant name of the operator.
    **Range**
    N/A.
  result.auditInfoList.[N].ipSource
    string    **Definition**
    IP address of the operator.
    **Range**
    N/A.
  result.total
    integer    **Definition**
    Number of audit logs.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "auditInfoList": [
      {
        "data": "string",
        "id": "string",
        "info": "string",
        "ipSource": "string",
        "module": "string",
        "operation": "string",
        "operator": "string",
        "operatorNickName": "string",
        "operatorTenantName": "string",
        "reason": "string",
        "time": "string",
        "userAgent": "string"
      }
    ],
    "total": 0
  },
  "status": "success",
  "trace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "status": "string",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
