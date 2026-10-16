# ListTaskCases

This API is used to obtain the case list associated with the task.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/test-suites/{{test_suit_id}}/tasks/{{task_id}}/test-cases`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    integer    path    Task ID.
  --test_suit_id
    required    integer    path    Project ID.
```

## Examples

```bash
hcloud CPTS ListTaskCases --cli-profile=profileName --project_id=value --task_id=1 --test_suit_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  message
    string    Response.
  test_cases
    array    Case list.
  test_cases.create_time
    string    Creation time.
  test_cases.id
    integer    Case ID.
  test_cases.name
    string    Case name.
  test_cases.parent_id
    integer    Directory ID.
  test_cases.status
    integer    Status (**0**: deleted; **1**: enabled; **2**: disabled).
  test_cases.type
    integer    Type (**1**: directory; **2**: case).
  test_cases.update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "string",
  "test_cases": [
    {
      "create_time": "2023-04-20T15:57:00.347632+08:00",
      "id": 447997,
      "name": "Sample cases.",
      "parent_id": 174582,
      "status": 1,
      "type": 0,
      "update_time": "2023-04-20T15:57:00.45281+08:00"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
