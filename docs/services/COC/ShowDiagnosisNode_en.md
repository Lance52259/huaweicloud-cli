# ShowDiagnosisNode

Query the details of the specified diagnostic steps under the specified diagnostic record.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/diagnosis/tasks/{{task_id}}/node/{{code}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --code
    required    string    path    Diagnostic step code
  --task_id
    required    string    path    Diagnostic work order ID
  --instance_id
    optional    string    query    Diagnosed instance ID
```

## Examples

```bash
hcloud COC ShowDiagnosisNode --cli-profile=profileName --code=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    error_code
  error_msg
    string    error_msg
  data.id
    string    id
  data.code
    string    code
  data.name
    string    Name of diagnostic step
  data.name_zh
    string    Name of diagnostic Steps (Chinese)
  data.diagnosis_task_id
    string    Diagnostic Task ID
  data.status
    string    Task status, including waiting, executing, failed, finish, cancel
  data.diagnosis_record_id
    string    Diagnostic step Primary key ID
  data.start_time
    string    The start time of the diagnostic steps
  data.end_time
    string    The end time of the diagnostic steps
  data.message
    string    The execution result of the diagnostic steps
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "code": "string",
    "diagnosis_record_id": "string",
    "diagnosis_task_id": "string",
    "end_time": "string",
    "id": "string",
    "message": "string",
    "name": "string",
    "name_zh": "string",
    "start_time": "string",
    "status": "string"
  },
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
