# ListInstanceSignPolicyExecutions

Get signature execution records list

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}/executions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud SWR ListInstanceSignPolicyExecutions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceSignPolicyExecutions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud SWR ListInstanceSignPolicyExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
