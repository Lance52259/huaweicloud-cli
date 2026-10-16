# NovaShowServerAction

This API is used to query a request of an ECS.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v2.1/{{project_id}}/servers/{{server_id}}/os-instance-actions/{{request_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --request_id
    required    string    path    Specifies the request ID.
  --server_id
    required    string    path    Specifies the ECS ID.
```

## Examples

```bash
hcloud ECS NovaShowServerAction --cli-profile=profileName --project_id=value --request_id=value --server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instanceAction.action
    string    Specifies the action name.
  instanceAction.instance_uuid
    string    Specifies the ECS ID in UUID format.
  instanceAction.message
    string    Specifies the result status of the action.
  instanceAction.project_id
    string    Specifies the project ID.
  instanceAction.request_id
    string    Specifies the request ID.
  instanceAction.start_time
    string    Specifies the time when the action was started.
  instanceAction.user_id
    string    Specifies the user ID.
  instanceAction.events.[N].event
    string    Specifies the action name.
  instanceAction.events.[N].finish_time
    string    Specifies the time when the event was completed.
  instanceAction.events.[N].result
    string    Specifies the execution result.
  instanceAction.events.[N].start_time
    string    Specifies the time when the event was started.
  instanceAction.events.[N].traceback
    string    Specifies the error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instanceAction": {
    "action": "create",
    "events": [
      {
        "event": "compute_build_and_run_instance",
        "finish_time": "2014-12-11T02:17:58.000000",
        "result": "Success",
        "start_time": "2014-12-11T02:17:50.000000",
        "traceback": null
      }
    ],
    "instance_uuid": "e723eb40-f56e-40f9-8c8c-caa517fe06ba",
    "message": null,
    "project_id": "89655fe61c4c4a08b9f3e7f9095441b8",
    "request_id": "req-5a429946-c9cc-45cc-b5bd-68864209e5cc",
    "start_time": "2014-12-11T02:17:49.000000",
    "user_id": "752be40780484291a9cc7ae50fff3e6d"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
