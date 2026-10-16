# ListInstanceSignPolicyExecTasks

Get list of images for signature execution task

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}/executions/{{execution_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    integer    path    Signature Policy Execution Record ID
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

1. Run `hcloud SWR ListInstanceSignPolicyExecTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceSignPolicyExecTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "execution_id": 1,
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
hcloud SWR ListInstanceSignPolicyExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    integer    Execution task ID
  tasks.[N].execution_id
    integer    Execution ID
  tasks.[N].job_id
    string    Job ID
  tasks.[N].status
    string    Execution task status
  tasks.[N].status_text
    string    Execution task status information
  tasks.[N].namespace
    string    Namespace
  tasks.[N].repository
    string    Repository name
  tasks.[N].created_at
    string    Creation time
  tasks.[N].updated_at
    string    Update time
  total
    integer    Total number of signature execution task records
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "created_at": "2020-12-01T07:06:35Z",
      "execution_id": 8,
      "id": 2,
      "job_id": "2d7c874a7407d6c40f016254",
      "namespace": "root",
      "repository": "libz",
      "status": "Success",
      "status_text": "",
      "updated_at": "2020-12-01T07:06:36Z"
    }
  ],
  "total": 2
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
