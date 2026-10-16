# ShowDiagnosisSummary

Query the result summary of the batch diagnostic task.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/diagnosis/tasks/{{task_id}}/summary`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --task_id
    required    string    path    Diagnostic work order ID
```

## Examples

```bash
hcloud COC ShowDiagnosisSummary --cli-profile=profileName --task_id=value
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
  status
    string    Work order status
  region
    string    region
  start_time
    integer    Start time
  instance_summary.[N].instance_id
    string    The ID of the diagnosed instance
  instance_summary.[N].instance_name
    string    The name of the diagnosed instance
  instance_summary.[N].progress
    integer    The diagnostic progress of the diagnosed instance
  instance_summary.[N].status
    string    Diagnosis task status, including waiting, executing, failed, finish, cancel
  instance_summary.[N].normal_item_num
    integer    The number of normal diagnostic items for the instance
  instance_summary.[N].abnormal_item_num
    integer    The number of abnormal diagnostic items of the instance
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "instance_summary": [
    {
      "abnormal_item_num": 0,
      "instance_id": "string",
      "instance_name": "string",
      "normal_item_num": 0,
      "progress": 0,
      "status": "string"
    }
  ],
  "region": "string",
  "start_time": 0,
  "status": "string"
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
