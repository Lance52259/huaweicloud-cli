# ShowRocketMqScalePreCheckInfo

This API is used to obtain pre-check information before expanding a RocketMQ instance.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/extend-check`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowRocketMqScalePreCheckInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    **Definition**
    Check item name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  success
    boolean    **Definition**
    Check item status.
    **Constraints**
    N/A
    **Range**
    - **true**: The check item is normal.
    - **false**: The check item is abnormal.
    **Default Value**
    N/A
  reason
    string    **Definition**
    Failure cause.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  risk
    string    **Definition**
    Risk level.
    **Constraints**
    N/A
    **Range**
    - **low**
    - **medium**
    - **high**
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "CPU",
  "reason": "",
  "risk": "low",
  "success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
