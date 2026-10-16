# ShowBuildRecordFullStages

Obtaining Information About Each Task Stage

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/record/{{record_id}}/full-stages`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --record_id
    required    string    path    Record ID, consisting of 36 digits, lowercase letters, and a combination of '-' groups.
  --cascade
    optional    boolean    query    It indicates whether to obtain steps using cascade query.
```

## Examples

```bash
hcloud CodeArtsBuild ShowBuildRecordFullStages --cli-profile=profileName --record_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result.build_stages.{*}.id
    string    Action ID.
  result.build_stages.{*}.status
    string    Action status.
  result.build_stages.{*}.status_code
    integer    Status code.
  result.build_stages.{*}.log_status
    string    Log status.
  result.build_stages.{*}.create_time
    string    Creation time.
  result.build_stages.{*}.schedule_time
    string    Build assignment time.
  result.build_stages.{*}.queued_time
    string    Build queuing duration.
  result.build_stages.{*}.start_time
    string    Start time.
  result.build_stages.{*}.finish_time
    string    End time.
  result.build_stages.{*}.duration
    integer    Build duration.
  result.build_stages.{*}.build_duration
    integer    Subtask build duration.
  result.build_stages.{*}.pending_duration
    integer    Wait time.
  result.build_stages.{*}.build_record_id
    string    Build record ID.
  result.build_stages.{*}.execution_id
    string    CloudOctopus task ID.
  result.build_stages.{*}.execution_stage_name
    string    Action name.
  result.build_stages.{*}.display_name
    string    Action name.
  result.build_stages.{*}.node_id
    integer    Node ID.
  result.build_stages.{*}.sequence
    integer    Sequence number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {},
  "result": {
    "build_stages": {
      "{*}": {
        "build_duration": 381,
        "build_record_id": "cb73dd66-c44a-4b41-aaf3-11d8076dd39d",
        "create_time": "2024-08-12T02:31:01+0800",
        "display_name": "Execute shell command",
        "duration": 44381,
        "execution_id": "j_z0R4wuT4",
        "execution_stage_name": "stage3",
        "finish_time": "2024-08-12T02:31:01+0800",
        "id": "62f6fe70-0da2-47e2-ada9-1a4b6b7b1f97",
        "log_status": null,
        "node_id": 81,
        "pending_duration": 44000,
        "queued_time": "2024-08-12T02:31:01+0800",
        "schedule_time": "2024-08-12T02:31:01+0800",
        "sequence": null,
        "start_time": "2024-08-12T02:31:01+0800",
        "status": "SUCCESS",
        "status_code": 5
      }
    }
  },
  "status": "success"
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
