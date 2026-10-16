# UpdateEntityConfiguration

This API is used to modify the parameters of a specified DB instance. The parameters can be the parameter template of a DB instance, group, or node.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID, which can be obtained by calling the API described in Querying Instances and Details. If you do not have an instance, call the API described in Creating a DB Instance to create one.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --entity_id
    required    string    body    **Definition**
    Instance ID, group ID, or node ID. You can call the API used for querying instances and details to obtain the value. If you do not have an instance, you can call the API used for creating a DB instance.
    **Constraints**
    N/A
    **Range**
    - If the DB instance type is cluster and the shard or config parameter template is to be changed, the value is the group ID. If the parameter template of the mongos node is changed, the value is the node ID.
    - If the DB instance type is replica set or single node, the value is the instance ID.
    **Default Value**
    N/A
  --parameter_values.{*}
    required    string    body    **Definition**
    Mapping between parameter names and parameter values. You can customize parameter values based on the parameters in the default parameter template.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DDS UpdateEntityConfiguration --cli-profile=profileName --project_id=value --instance_id=value --entity_id=value --parameter_values.{*}=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**
    The ID of the asynchronous task for modifying instance parameters.
    **Range**
    N/A
  restart_required
    boolean    **Definition**
    Check whether the instance, group, or node needs to be restarted after parameter modification.
    **Range**
    - If the value is false, the instance does not need to be restarted.
    - If the value is true, the instance needs to be restarted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "bf26cf3c-d046-4080-bb45-f114be7afa5f",
  "result_required": false
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
