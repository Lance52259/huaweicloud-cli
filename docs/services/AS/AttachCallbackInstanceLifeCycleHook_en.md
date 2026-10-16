# AttachCallbackInstanceLifeCycleHook

This interface is used to call back the lifecycle hook specified by a scaling instance based on the lifecycle action key or based on the instance ID and lifecycle hook name.If your custom operations were successful before the timeout duration elapses, select Abandon or Continue to complete the lifecycle action.If you require more time to complete your custom operations, select Extend Timeout to enable the instance to remain in a wait state for an additional hour.The callback operation can be performed only when the lifecycle hook of the target instance is in HANGING state.

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/callback`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --lifecycle_action_result
    required    string    body    Specifies the lifecycle callback action.
    
    ABANDON: terminates the instance.
    CONTINUE: continues the instance.
    EXTEND: extends the timeout duration, one hour each time.
  --instance_id
    optional    string    body    Specifies the instance ID.When a lifecycle callback object is specified, this parameter is mandatory if the lifecycle_action_key parameter is not used.
  --lifecycle_action_key
    optional    string    body    Specifies the lifecycle operation token, which is obtained by calling the API for querying instance suspension.When specifying a lifecycle callback object, this field is mandatory if the instance_id parameter is not used. If both this parameter and the instance_id parameter are used, preferentially use this parameter for callback.
  --lifecycle_hook_name
    optional    string    body    Specifies the lifecycle hook name.When a lifecycle callback object is specified, this parameter is mandatory if the lifecycle_action_key parameter is not used.
```

## Examples

1. Run `hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_id": "value",
    "lifecycle_action_key": "value",
    "lifecycle_action_result": "value",
    "lifecycle_hook_name": "value"
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS AttachCallbackInstanceLifeCycleHook --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
