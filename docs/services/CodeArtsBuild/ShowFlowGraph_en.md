# ShowFlowGraph

Obtaining a Directed Acyclic Graph of Build Records (To Be Offline)

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v3/{{build_flow_record_id}}/flow-graph`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --build_flow_record_id
    required    string    path    Parent Task Construction Record ID
```

## Examples

```bash
hcloud CodeArtsBuild ShowFlowGraph --cli-profile=profileName --build_flow_record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    status
  message
    string    Message
  err_code
    string    Error Code
  result.edges.[N].from
    string    Dependent Subtask ID.
  result.edges.[N].to
    string    ID of the depended subtask.
  result.vertices.[N].id
    string    Subtask Construction Record ID
  result.vertices.[N].status
    string    Subtask Execution Status
  result.vertices.[N].display_name
    string    Specifies the subtask name
  result.vertices.[N].build_duration
    integer    Subtask Construction Duration
  result.vertices.[N].start_time
    string    Start time of a sub-job
  result.vertices.[N].finish_time
    string    End time of a sub-job
  result.vertices.[N].build_no
    string    Subtask Construction ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "edges": [
      {
        "from": "d5587caf-05d7-42af-8ed2-daa20eb1de1b",
        "to": "af81a8ff-1d53-4e0a-9108-fa7880366e73"
      }
    ],
    "vertices": [
      {
        "build_duration": 38156,
        "build_no": "535",
        "display_name": "job4",
        "finish_time": "2020-12-30T17:33:27+08:00",
        "id": "7607d919-6c21-43b3-a06e-ee016ff8e7c7",
        "start_time": "2020-12-30T17:33:11+08:00",
        "status": "SUCCESS"
      }
    ]
  },
  "success": true
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
