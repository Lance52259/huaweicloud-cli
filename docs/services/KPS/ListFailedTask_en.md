# ListFailedTask

Queries information about failed tasks, such as binding and unbinding tasks.

- Service: KPS (KPS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/failed-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of items displayed per page. Default value: 1000
  --offset
    optional    integer    query    Offset of the failed task information list.
```

## Examples

```bash
hcloud KPS ListFailedTask --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of failed tasks.
  tasks.[N].task_id
    string    VM ID.
  tasks.[N].operate_type
    string    Operation type of a task. It can be:
             - FAILED_RESET: reset
             - FAILED_REPLACE: replace
              - FAILED_UNBIND: unbind
  tasks.[N].task_time
    string    Task time
  tasks.[N].task_error_code
    string    Error code of a task failure
  tasks.[N].task_error_msg
    string    Error code of a task failure
  tasks.[N].server_name
    string    VM Name
  tasks.[N].server_id
    string    VM ID.
  tasks.[N].keypair_name
    string    Key pair name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    {
      "keypair_name": "KeyPair-xt",
      "operate_type": "RUNNING_RESET",
      "server_id": "c9aa197b-a6b6-4c33-b3a6-fa0b4ec50006",
      "server_name": "Test",
      "task_error_code": null,
      "task_error_msg": "Update public key error",
      "task_id": "aee8d2fe-5484-4753-9177-5a38dc15546c",
      "task_time": "1523342130000"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
