# ShowLease

This API is used to obtain the available duration of a running notebook instance.
This API applies to the following scenario: When you need to know how long a notebook instance can remain running to properly arrange tasks, you can use this API to query the available duration of it. Before using this API, ensure that you have logged in to the system and have the permission to access the target notebook instance. In addition, the notebook instance must be running. After this API is called, the system returns the available duration of the specified notebook instance. If you do not have the permission to access the specified notebook instance or the notebook instance is not running, the API will return an error message. If the specified notebook instance is not found or the query fails, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/{{id}}/lease`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowLease --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_at
    integer    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  duration
    integer    **Definition**: Instance runtime, which is calculated based on the instance creation time. If the instance creation time plus the runtime is greater than the current time, the system automatically stops the instance.
    **Range**: N/A
  enable
    boolean    **Definition**: Specifies whether to enable auto stop.
    **Range**: Boolean
    - **true**: Auto stop is enabled.
    - **false**: Auto stop is disabled.
  type
    string    **Definition**: Auto stop type.
    **Range**:
    - **TIMING**: auto stop
    - **IDLE**: stop when idle
  update_at
    integer    **Definition**: Time (UTC) when the instance is last updated (excluding liveness check), accurate to millisecond.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": 1638841744515,
  "duration": 3600000,
  "enable": true,
  "type": "TIMING",
  "update_at": 1638842905925
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
