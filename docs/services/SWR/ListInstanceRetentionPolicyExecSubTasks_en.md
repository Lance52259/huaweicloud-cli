# ListInstanceRetentionPolicyExecSubTasks

Get list of image versions for retention policy execution task

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/retention/policies/{{policy_id}}/executions/{{execution_id}}/tasks/{{task_id}}/subtasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --task_id
    required    integer    path    Task ID
  --limit
    optional    integer    query    Number of results to return, default is 10, maximum is 100. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --offset
    optional    integer    query    Starting index, default value is 0. **Note: offset and limit parameters must be used together, offset must be 0 or a multiple of limit.**
  --status
    optional    string    query    Status, options: Initialized, Pending, InProgress, Succeed, Failed, Stopped
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR ListInstanceRetentionPolicyExecSubTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR ListInstanceRetentionPolicyExecSubTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "execution_id": 1,
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value",
    "task_id": 1
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR ListInstanceRetentionPolicyExecSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sub_tasks.[N].id
    integer    Subtask ID
  sub_tasks.[N].job_id
    integer    Internal task ID
  sub_tasks.[N].namespace
    string    Namespace name
  sub_tasks.[N].repository
    string    Artifact repository
  sub_tasks.[N].tag
    string    Artifact version
  sub_tasks.[N].digest
    string    SHA256 value
  sub_tasks.[N].action
    string    Aging action, DEL
  sub_tasks.[N].status
    string    Status, Initialized, Pending, InProgress, Succeed, Failed, Stopped
  sub_tasks.[N].status_text
    string    Status information
  sub_tasks.[N].op_time
    string    Start time
  total
    integer    Total number of aging policy execution subtasks
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "subtasks": [
    {
      "digest": "sha256:ad6600f44974db05ec31e84d765923bc34ccc654d62dd915ba208b961fe83425",
      "id": 694,
      "job_id": "cad53dfc907c167edc563ac0",
      "namespace": "retention",
      "op_time": "2021-02-01T03:53:41.4285Z",
      "repository": "cuda-vector-add",
      "status": "Succeed",
      "status_text": "",
      "tag": "with-tools"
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
