# ShowDeploymentForm

This API is used to query the number of replicas, shards, and nodes corresponding to a specified instance or deployment mode.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/deployment-form`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --consistency
    optional    string    query    **Definition**:
    Transaction consistency type.
    **Constraints**:
    N/A
    **Range**:
    - strong
    - eventual
    **Default Value**:
    N/A
  --consistency_protocol
    optional    string    query    **Definition**:
    Replica consistency protocol.
    **Constraints**:
    N/A
    **Range**:
    - quorum
    - paxos
    **Default Value**:
    N/A
  --engine_version
    optional    string    query    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --instance_id
    optional    string    query    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --solution
    optional    string    query    **Definition**:
    Solution template name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ShowDeploymentForm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ShowDeploymentForm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "consistency": "value",
    "consistency_protocol": "value",
    "engine_version": "value",
    "instance_id": "value",
    "solution": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ShowDeploymentForm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  initial_node_num
    integer    **Definition**:
    Number of initial nodes. If solution is set to triset, this parameter is returned. Otherwise, null is returned.
    **Range**:
    N/A
  solution
    string    **Definition**:
    Solution template name.
    **Range**:
    N/A
  shard_num
    integer    **Definition**:
    Number of shards.
    **Range**:
    N/A
  replica_num
    integer    **Definition**:
    Number of replicas.
    **Range**:
    N/A
  each_expand_nodes
    integer    **Definition**:
    Minimum number of nodes to be added each time.
    **Range**:
    N/A
  max_shard_count
    integer    **Definition**:
    Maximum number of shards.
    **Range**:
    N/A
  each_shard_num
    integer    **Definition**:
    Number of nodes per shard.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "initial_node_num": 3,
  "replica_num": 3,
  "shard_num": 1,
  "solution": "triset"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
