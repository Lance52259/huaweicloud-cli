# ShowLifeCycleHook

This interface is used to query details about a specified lifecycle hook by AS group ID and lifecycle hook name.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_lifecycle_hook/{{scaling_group_id}}/{{lifecycle_hook_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --lifecycle_hook_name
    required    string    path    Specifies the lifecycle hook name.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
```

## Examples

```bash
hcloud AS ShowLifeCycleHook --cli-profile=profileName --project_id=value --lifecycle_hook_name=value --scaling_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  lifecycle_hook_name
    string    Specifies the lifecycle hook name.
  lifecycle_hook_type
    string    Specifies the lifecycle hook type.
    
    INSTANCE_TERMINATING
    INSTANCE_LAUNCHING
  default_result
    string    Specifies the default lifecycle hook callback operation.
    
    ABANDON
    CONTINUE
  default_timeout
    integer    Specifies the lifecycle hook timeout duration in the unit of second.
  notification_topic_urn
    string    Specifies a unique topic in SMN.
  notification_topic_name
    string    Specifies the topic name in SMN.
  notification_metadata
    string    Specifies the notification message.
  create_time
    string    Specifies the UTC-compliant time when the lifecycle hook is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2016-11-18T04:01:34Z",
  "default_result": "CONTINUE",
  "default_timeout": 3600,
  "lifecycle_hook_name": "test-hook1",
  "lifecycle_hook_type": "INSTANCE_LAUNCHING",
  "notification_topic_name": "gsh",
  "notification_topic_urn": "urn:smn:regionId:b53e5554fad0494d96206fb84296510b:gsh"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
