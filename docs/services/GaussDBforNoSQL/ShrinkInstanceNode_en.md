# ShrinkInstanceNode

This API is used to delete nodes from a specified cluster instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/reduce-node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --node_list.[N]
    optional    array<string>    body    The ID of the node to be deleted. The node must support scale-in. If this parameter is not transferred, the number of nodes to be deleted is specified based on the internal policy of the system.
    - Either num or node_list must be set.
      - If node_list is passed, the value must be 1 for GeminiDB Redis and ranges 1 to 10 for GeminiDB Cassandra.
      - If the values of num and node_list are transferred at the same time, the value of node_list is used.
    - If the value of node_list is empty, scale-in is performed on random nodes. If the value of node_list is not empty, the scale-in is performed based on the specified node ID.
    - Before scale-in, do not directly connect a node to prevent service interruption caused by scale-in.
  --num
    optional    integer    body    The number of nodes that are reduced randomly.
    - For GeminiDB Cassandra instances, the value ranges 1 to 10.
    - For GeminiDB Redis instances, the value is 1.
    If the client is directly connected to a node, you are not advised to delete nodes randomly.
```

## Examples

1. Run `hcloud GaussDBforNoSQL ShrinkInstanceNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShrinkInstanceNode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "num": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShrinkInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
