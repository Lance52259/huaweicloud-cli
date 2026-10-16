# ListHookInstances

After a lifecycle hook is added, when an AS group performs a scaling action, the lifecycle hook suspends the target instance and sets it to be in waiting state. You can query the instance suspension based on search criteria.Search instance suspension by instance ID.If no search criteria are specified, the suspension about all instances in the specified AS group is queried by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_instance_hook/{{scaling_group_id}}/list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --instance_id
    optional    string    query    Specifies the AS instance ID.
```

## Examples

```bash
hcloud AS ListHookInstances --cli-profile=profileName --project_id=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_hanging_info.[N].lifecycle_hook_name
    string    Specifies the lifecycle hook name.
  instance_hanging_info.[N].lifecycle_action_key
    string    Specifies the lifecycle action key, which determines the lifecycle callback object.
  instance_hanging_info.[N].instance_id
    string    Specifies the AS instance ID.
  instance_hanging_info.[N].scaling_group_id
    string    Specifies the AS group ID.
  instance_hanging_info.[N].lifecycle_hook_status
    string    Specifies the lifecycle hook status.
    
    HANGING: suspends the instance.
    CONTINUE: continues the instance.
    ABANDON: terminates the instance.
  instance_hanging_info.[N].timeout
    string    Specifies the timeout duration in the format of "YYYY-MM-DDThh:mm:ssZ". The time is UTC-compliant.
  instance_hanging_info.[N].default_result
    string    Specifies the default lifecycle hook callback operation.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_hanging_info": [
    {
      "default_result": "ABANDON",
      "instance_id": "b25c1589-c96c-465b-9fef-d06540d1945c",
      "lifecycle_action_key": "6ebe6e72-4b09-4adb-ae4a-a91dc0560069",
      "lifecycle_hook_name": "hook-test",
      "lifecycle_hook_status": "HANGING",
      "scaling_group_id": "e5d27f5c-dd76-4a61-b4bc-a67c5686719a",
      "timeout": "2016-11-15T06:43:41Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
