# ListInstanceSignPolicyExecutions

Get signature execution records list

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}/executions`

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
    required    integer    path    Policy ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceSignPolicyExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceSignPolicyExecutions --skeleton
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
hcloud SWR ListInstanceSignPolicyExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  executions.[N].id
    integer    Record ID
  executions.[N].policy_id
    integer    Policy ID
  executions.[N].status
    string    Status
  executions.[N].status_text
    string    Status details
  executions.[N].total
    integer    Total count
  executions.[N].failed
    integer    Number of failures
  executions.[N].succeed
    integer    Number of successes
  executions.[N].in_progress
    integer    Number in progress
  executions.[N].stopped
    integer    Number stopped
  executions.[N].trigger
    string    Trigger type
  executions.[N].created_at
    string    Creation time
  executions.[N].updated_at
    string    Update time
  total
    integer    Total number of execution records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "executions": [
    {
      "created_at": "2020-12-03T12:21:38.51851Z",
      "failed": 0,
      "id": 114204,
      "in_progress": 0,
      "policy_id": 12,
      "status": "Failed",
      "status_text": "failed to fetch artifacts",
      "stopped": 0,
      "succeed": 0,
      "total": 0,
      "trigger": "manual",
      "updated_at": "0001-01-01T00:00:00Z"
    }
  ],
  "total": 10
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
