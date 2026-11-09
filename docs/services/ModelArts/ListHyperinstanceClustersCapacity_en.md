# ListHyperinstanceClustersCapacity

This API is used to obtain the logical capacity calculation result of a specified hyper instance cluster. It is used when you need to know the resource usage and capacity planning of a supernode cluster for resource management and optimization. Before using this API, ensure that you have logged in to the system and have the permission to query the logical capacity of a supernode cluster, and the specified supernode cluster exists. After the query, the API returns the logical capacity calculation result of a specified supernode cluster, including the available capacity information. If you do not have the required permission to perform the operation, the specified supernode cluster does not exist, or the cluster ID is invalid, the API returns an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/hyperinstance/cluster-capacity-evaluations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    body    AZs.
  --flavor
    optional    string    body    Flavor name.
  --hyperinstance_cluster_ids.[N]
    optional    array<string>    body    Supernode cluster ID list.
  --resource_flavor
    optional    string    body    Resource flavor.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListHyperinstanceClustersCapacity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListHyperinstanceClustersCapacity --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "string",
    "flavor": "string",
    "hyperinstance_cluster_ids": [
      {}
    ],
    "resource_flavor": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListHyperinstanceClustersCapacity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  capacities.[N].flavor
    string    Flavor name.
  capacities.[N].availability_zone
    string    AZ ID.
  capacities.[N].hyperinstance_cluster_id
    string    Supernode cluster ID.
  capacities.[N].hyperinstance_cluster_name
    string    Supernode cluster name.
  capacities.[N].resource_flavor
    string    Resource flavor.
  capacities.[N].is_sold_out
    boolean    On-sale status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacities": [
    {
      "availability_zone": "cn-east-3a",
      "flavor": "kat3ne-8.48xlarge.8.800t.matrix",
      "hyperinstance_cluster_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "hyperinstance_cluster_name": "production-cluster-1",
      "is_sold_out": true,
      "resource_flavor": "gpu.8xlarge"
    },
    {
      "availability_zone": "cn-east-3b",
      "flavor": "kat3ne-16.96xlarge.16.1600t.matrix",
      "hyperinstance_cluster_id": "b2c3d4e5-f6a7-8901-bcde-f23456789012",
      "hyperinstance_cluster_name": "production-cluster-2",
      "is_sold_out": true,
      "resource_flavor": "gpu.16xlarge"
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
