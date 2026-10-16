# DeleteScalingInstance

This interface is used to remove a specified instance from an AS group.You can remove instances only in INSERVICE state and only when the number of instances after the removal is greater than or equal to the minimum number of instances allowed.You can remove instances from an AS group only when no scaling action is in progress.

- Service: AS (AS)
- API Version: v1
- Request: `DELETE /autoscaling-api/v1/{{project_id}}/scaling_group_instance/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID. For details, see Querying Instances in an AS Group(https://support.huaweicloud.com/intl/en-us/api-as/as_06_0301.html).
  --instance_delete
    optional    string    query    Specifies whether an instance is deleted when it is removed from the AS group.Options:no (default): The instance will not be deleted.yes: The instance will be deleted.
```

## Examples

```bash
hcloud AS DeleteScalingInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
