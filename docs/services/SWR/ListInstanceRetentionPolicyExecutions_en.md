# ListInstanceRetentionPolicyExecutions

Get list of retention policy execution records

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}/executions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Enterprise Repository Instance ID
  --namespace_name
    required    string    path    Namespace Name
  --policy_id
    required    integer    path    Retention Policy ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceRetentionPolicyExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRetentionPolicyExecutions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceRetentionPolicyExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  executions.[N].id
    integer    Aging policy execution ID
  executions.[N].policy_id
    integer    Aging policy ID
  executions.[N].dry_run
    boolean    Whether to run in simulation mode
  executions.[N].status
    string    Execution status, InProgress, Succeed, Failed, Stopped
  executions.[N].trigger
    string    Trigger type, scheduled or manual
  executions.[N].start_time
    string    Start time
  executions.[N].end_time
    string    End time
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "executions": [
      {
        "dry_run": false,
        "end_time": "2021-02-01T03:49:58Z",
        "id": 112,
        "policy_id": 38,
        "start_time": "2021-02-01T03:49:58Z",
        "status": "Succeed",
        "trigger": "manual"
      }
    ],
    "total": 1
  }
]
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
