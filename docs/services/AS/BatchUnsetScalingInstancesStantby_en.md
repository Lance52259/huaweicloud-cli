# BatchUnsetScalingInstancesStantby

Add or remove instances to or from an AS group in batches.Configure instance protection or cancel the configuration for the instances in an AS group in batches.Set the standby mode or cancel the setting for the instances in an AS group in batches.NOTE:A batch operation can be performed on a maximum of 50 instances at a time. After instances are added to an AS group, the number of instances in the AS group cannot be greater than the maximum number of instances. After instances are removed from an AS group, the number of instances in the AS group cannot be less than the minimum number of instances.Instances can be added to an AS group only when the AS group is in the INSERVICE state and has no scaling action in progress.You can remove instances from an AS group only when no scaling action is in progress.To add instances to an AS group, ensure that the AZ of the instances falls within that of the AS group.Only instances in INSERVICE state can be removed from an AS group. Instance protection can be enabled or disabled only for INSERVICE instances.When the capacity of an AS group is automatically decreased, the instances with instance protection enabled will not be removed from the AS group.If the listener bound to the instance to be removed is the same as the listener in the AS group, the listener will be unbound from the instance. If the listener bound to the instance to be removed is different from the listener in the AS group, the binding relationship between the listener and instance will be reserved.

- Service: AS (AS)
- API Version: v1
- Request: `POST 05 /autoscaling-api/v1/{{project_id}}/scaling_group_instance/{{scaling_group_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --action
    required    string    body    Specifies an action to be performed on instances in batches. The options are as follows:ADD: adds instances to the AS group.REMOVE: removes instances from the AS group.PROTECT: enables instance protection.UNPROTECT: disables instance protection.ENTER_STANDBY: sets instances to standby mode.EXIT_STANDBY: cancels standby mode for instances.
  --instances_id.[N]
    required    array<string>    body    Specifies the ECS ID.
  --instance_append
    optional    string    body    Specifies whether to add new instances when certain existing instances enter standby mode.Options:no (default): No new instances will be added.yes: New instances will be added.This parameter takes effect only when action is set to ENTER_STANDBY.
  --instance_delete
    optional    string    body    Specifies whether to delete an instance when it is removed from an AS group.Options:no (default): The instance will not be deleted.yes: The instance will be deleted.This parameter takes effect only when the action is set to REMOVE.
```

## Examples

1. Run `hcloud AS BatchUnsetScalingInstancesStantby --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS BatchUnsetScalingInstancesStantby --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "instance_append": "value",
    "instance_delete": "value",
    "instances_id": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

```bash
hcloud AS BatchUnsetScalingInstancesStantby --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
