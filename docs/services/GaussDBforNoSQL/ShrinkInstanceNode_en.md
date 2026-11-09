# ShrinkInstanceNode

This API is used to delete nodes from a specified cluster instance.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/reduce-node`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforNoSQL ShrinkInstanceNode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforNoSQL ShrinkInstanceNode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "num": 0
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
hcloud GaussDBforNoSQL ShrinkInstanceNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID
  order_id
    string    Order ID. This parameter is returned when a yearly/monthly instance is created.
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
