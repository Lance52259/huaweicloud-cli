# ListAuditLogs

Get Upload and Download Audit Logs

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/audit-logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --operation
    required    string    query    Type, currently supports pull, delete, create
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListAuditLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListAuditLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "operation": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListAuditLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  audit_logs.[N].id
    integer    Audit log ID
  audit_logs.[N].operation
    string    Operation (e.g., create, update, delete)
  audit_logs.[N].resource_type
    string    Resource type
  audit_logs.[N].resource
    string    Resource name
  audit_logs.[N].username
    string    User ID
  audit_logs.[N].op_time
    string    Operation time
  total
    integer    Total number of audit logs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "audit_logs": [
    {
      "id": 138,
      "op_time": "2020-12-24T11:19:54.907Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-f279f0f6-45d9-11eb-b153-02550a00004a"
    },
    {
      "id": 137,
      "op_time": "2020-12-24T11:17:32.815Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-9dabde3d-45d9-11eb-83a4-02550a000048"
    },
    {
      "id": 136,
      "op_time": "2020-12-24T10:50:26.372Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-d4613172-45d5-11eb-a8bc-02550a000045"
    }
  ],
  "total": 3
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
