# ShowVolumeExpandConfig

This API is used to query the automatic disk storage expansion configuration covering whether this feature is enabled, the threshold, increase, and upper limit.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/auto-volume-expand`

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
hcloud RocketMQ ShowVolumeExpandConfig --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  auto_volume_expand_enable
    boolean    **Definition**
    Whether to enable automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  expand_threshold
    integer    **Definition**
    Threshold for triggering automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    20%–80%
    **Default Value**
    N/A
  max_volume_size
    integer    **Definition**
    Upper limit of automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  expand_increment
    integer    **Definition**
    Proportion of each automatic disk storage expansion.
    **Constraints**
    N/A
    **Range**
    10%–100%
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auto_volume_expand_enable": true,
  "expand_increment": 10,
  "expand_threshold": 80,
  "max_volume_size": 1000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
