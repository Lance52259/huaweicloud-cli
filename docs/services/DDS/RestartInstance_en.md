# RestartInstance

This API is used to restart a DB instance.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/restart`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --target_id
    required    string    body    **Definition**
    The ID of the object to be restarted, which can be obtained by calling the API for querying instances. If you do not have an instance, you can call the API used for creating an instance.
    **Constraints**
    You cannot restart the primary node when the node in the Available state.
    **Range**
    When you restart the entire DB instance, the value is the DB instance ID.
    When you restart a shard or config group of a cluster instance, the value is the ID of the shard or config group.
    When you restart a single node, the value is the ID of the node.
    **Default Value**
    N/A
  --is_force
    optional    boolean    body    **Definition**
    Whether to forcibly restart the instance.
    **Constraints**
    Only nodes in the abnormal state can be forcibly restarted. Read replicas cannot be forcibly restarted.
    **Range**
    true: Abnormal nodes can be forcibly restarted.
    false: Nodes are restarted normally.
    **Default Value**
    false
  --is_serial
    optional    boolean    body    **Definition**
    Whether to restart nodes one by one.
    **Constraints**
    This API applies only to replica set instances.
    **Range**
    true: Nodes are restarted one by one.
    false: Nodes are restarted concurrently.
    **Default Value**
    false
  --target_type
    optional    string    body    **Definition**
    The type of the object to restart.
    **Constraints**
    This parameter is mandatory when you restart one or more nodes of a cluster instance.
      Set the value to mongos if mongos nodes are restarted.
      Set the value to shard if shard nodes are restarted.
      Set the value to config if config nodes are restarted.
      This parameter is not specified when a DB instance (cluster, replica set, or single node) is restarted.
    **Range**
    - mongos
    - shard
    - config
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS RestartInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS RestartInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_force": true,
    "is_serial": true,
    "target_id": "string",
    "target_type": "mongos"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS RestartInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
