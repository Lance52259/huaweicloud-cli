# ShowUpgradeInstanceVersion

This API is used to query the RocketMQ instance version information.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/rocketmq/instances/{{instance_id}}/upgrade`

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
hcloud RocketMQ ShowUpgradeInstanceVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  current_version
    string    **Definition**
    Current version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  latest_version
    string    **Definition**
    Latest version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_version": "2.7.1-h0.cbu.dms.100.r0",
  "latest_version": "2.7.1-h0.cbu.dms.101.r0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
