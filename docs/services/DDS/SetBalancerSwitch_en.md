# SetBalancerSwitch

This API is used to enable or disable cluster balancing.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/balancer/{{action}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    path    Specifies whether to enable or disable cluster balancing. The value can be start or stop.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS SetBalancerSwitch --cli-profile=profileName --project_id=value --action=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Indicates the job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "8ba344ca-2225-4d33-86d7-cb3838cff74c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
