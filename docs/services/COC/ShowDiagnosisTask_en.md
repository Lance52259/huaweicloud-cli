# ShowDiagnosisTask

Query the details of a single diagnostic task.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/diagnosis/tasks/{{task_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Diagnostic work order ID
  --instance_id
    optional    string    query    It is not mandatory. The ID of the diagnosed instance should be passed in to query the diagnosis report of that instance
```

## Examples

```bash
hcloud COC ShowDiagnosisTask --cli-profile=profileName --task_id=value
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
  data.domain_id
    string    The domain ID to which the diagnostic record belongs
  data.project_id
    string    The project ID to which the diagnosed instance belongs
  data.user_id
    string    The user ID to which the diagnosis record belongs
  data.user_name
    string    The user name to which the diagnosis record belongs
  data.progress
    integer    Diagnosis progress
  data.work_order_id
    string    Diagnostic task work order ID
  data.instance_id
    string    The ID of the diagnosed instance
  data.instance_name
    string    The name of the diagnosed instance
  data.type
    string    Diagnosed instance categories, such as ECS, RDS, etc
  data.status
    string    The diagnostic task status and execution status
  data.start_time
    string    The creation time follows the RFC3339 specification and is accurate to the second
    Such as：2020-09-01T18:50:20Z
  data.end_time
    string    The end time follows the RFC3339 specification and is accurate to the second
    Such as：2020-09-01T18:50:20Z
  data.instance_num
    integer    The number of diagnosed cases
  data.os_type
    string    The type of operating system of the diagnosed instance
  data.region
    string    The region where the diagnosed instance is located
  data.region
    string    The region to which the resource to be diagnosed belongs
  data.node_list.[N]
    array<string>    Single diagnostic step result object
  data.message
    string    Diagnosis result
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "code": "string",
    "domain_id": "string",
    "end_time": "string",
    "id": "string",
    "instance_id": "string",
    "instance_name": "string",
    "instance_num": 0,
    "message": "string",
    "node_list": [
      {
        "code": "string",
        "diagnosis_task_id": "string",
        "id": "string",
        "name": "string",
        "name_zh": "string",
        "status": "string"
      }
    ],
    "os_type": "string",
    "progress": 0,
    "project_id": "string",
    "region": "string",
    "start_time": "string",
    "status": "string",
    "type": "string",
    "user_id": "string",
    "user_name": "string",
    "work_order_id": "string"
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
