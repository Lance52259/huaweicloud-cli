# ListInstanceRetentionPolicyExecTasks

Get list of images for retention policy execution task

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}/executions/{{execution_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --execution_id
    required    integer    path    Retention Policy Execution Record ID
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
  --status
    optional    string    query    Status, options: Initialized, Pending, InProgress, Succeed, Failed, Stopped
```

## Examples

1. Run `hcloud SWR ListInstanceRetentionPolicyExecTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRetentionPolicyExecTasks --skeleton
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
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud SWR ListInstanceRetentionPolicyExecTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].id
    integer    Aging policy execution task ID
  tasks.[N].execution_id
    integer    Aging policy execution ID
  tasks.[N].repository
    string    Artifact repository name
  tasks.[N].job_id
    string    Task name
  tasks.[N].status
    string    Execution status
  tasks.[N].status_code
    integer    Status code
  tasks.[N].status_revision
    integer    Status revision
  tasks.[N].start_time
    string    Start time
  tasks.[N].end_time
    string    End time
  tasks.[N].total
    integer    Total number of versions
  tasks.[N].retained
    integer    Total number of retained versions
  total
    integer    Total number of aging policy execution tasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "end_time": "2021-02-01T03:53:41Z",
      "execution_id": 113,
      "id": 2439,
      "job_id": "cad53dfc907c167edc563ac0",
      "repository": "cuda-vector-add",
      "retained": 1,
      "start_time": "2021-02-01T03:53:32Z",
      "status": "Succeed",
      "status_code": 3,
      "status_revision": 1612151612,
      "total": 1
    }
  ],
  "total": 1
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
