# UnbindPublicGateway

This API is used to unbind a public gateway from a node in a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/public-gateway`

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
  --node_id
    required    string    path    **Definition**
    ID of the node to which the public gateway rule is to be bound.
    **Constraints**
    Select the mongos node for a cluster instance and the primary or secondary node for a replica set instance.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud DDS UnbindPublicGateway --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  instance_name
    string    **Definition**
    Instance name.
    **Range**
    N/A
  node_id
    string    **Definition**
    Node ID.
    **Range**
    N/A
  node_name
    string    **Definition**
    Node name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "9136fd2a9fcd405ea4674276ce36dae8in02",
  "instance_name": "dds-4352",
  "node_id": "52a4c096bb1f455d8d866956a959519eno02",
  "node_name": "dds-4352_replica_node_1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
