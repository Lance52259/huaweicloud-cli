# ShowPipleineStatus

Obtains the pipeline status, phase, and task information.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/pipelines/{{pipeline_id}}/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --pipeline_id
    required    string    path    ID of the pipeline whose status is to be obtained.
  --build_id
    optional    string    query    ID of the execution whose status is to be obtained.
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipleineStatus --cli-profile=profileName --pipeline_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  build_id
    string    Pipeline execution ID.
  detail_url
    string    URL of the pipeline details page.
  elapsed_time
    string    Execution duration.
  end_time
    string    Execution end time.
  executor
    string    Executor.
  outcome
    string    Pipeline execution result. The value can be **success**, **error**, or **aborted**.
  parameters
    array    Pipeline parameters.
  parameters.name
    string    Parameter name.
  parameters.value
    string    Parameter value.
  pipeline_id
    string    Pipeline ID.
  pipeline_name
    string    Pipeline name.
  start_time
    string    Execution start time.
  states
    array    Pipeline execution status.
  states.children
    array    Subtask running information (empty for a task)
  states.children.children
    array    Subtask running information (empty for a task)
  states.children.detail_url
    string    URL of job running records.
  states.children.elapsed_time
    string    Running duration.
  states.children.end_time
    string    Execution end time.
  states.children.error_code
    string    Error code.
  states.children.error_msg
    string    Error message.
  states.children.id
    string    Stage or job ID.
  states.children.name
    string    Stage or job name.
  states.children.outcome
    string    Running result. The value can be **success**, **error**, or **aborted**.
  states.children.start_time
    string    Execution start time.
  states.children.status
    string    Running status. The value can be **waiting**, **running**, **verifying**, **suspending**, or **completed**.
  states.children.type
    string    Type (stage/job)
  states.detail_url
    string    URL of job running records.
  states.elapsed_time
    string    Running duration.
  states.end_time
    string    Execution end time.
  states.error_code
    string    Error code.
  states.error_msg
    string    Error message.
  states.id
    string    Stage or job ID.
  states.name
    string    Stage or job name.
  states.outcome
    string    Running result. The value can be **success**, **error**, or **aborted**.
  states.start_time
    string    Execution start time.
  states.status
    string    Running status. The value can be **waiting**, **running**, **verifying**, **suspending**, or **completed**.
  states.type
    string    Type (stage/job)
  status
    string    Pipeline running status. The value can be **waiting**, **running**, **verifying**, **suspending**, and **completed**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "build_id": "22",
  "detail_url": "https://example.com/pipeline/detail/36ec78d912d6428bbe4a3a8ed357d176",
  "elapsed_time": "14",
  "end_time": "2020-06-11 11:54:23\"",
  "executor": "executor",
  "outcome": "error",
  "parameters": [
    {
      "$ref": "#/definitions/PipelineParameter/example"
    }
  ],
  "pipeline_id": "36ec78d912d6428bbe4a3a8ed357d176",
  "pipeline_name": "pipeline-202004241544382",
  "start_time": "2020-06-11 11:54:08",
  "states": [
    {
      "$ref": "#/definitions/PipelineStateStatus/example"
    }
  ],
  "status": "waiting"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
