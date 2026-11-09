# ListHyperinstanceGroupsCapacity

This API is used to obtain the capacity calculation result of hyper instance groups.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v1/{{project_id}}/dev-servers/hyperinstance/group-capacity-evaluations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    **Definition**: AZ.
    **Default Value**: N/A
  --hyperinstance_group_ids.[N]
    required    array<string>    body    **Definition**: ID list of hyperinstance groups.
    **Default Value**: N/A
    **Range**: 1 to 5
  --resource_flavor
    required    string    body    **Definition**: Flavor name.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListHyperinstanceGroupsCapacity --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListHyperinstanceGroupsCapacity --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone": "string",
    "hyperinstance_group_ids": [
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
hcloud ModelArts ListHyperinstanceGroupsCapacity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  capacities.[N].availability_zone
    string    **Definition**: AZ.
    **Default Value**: N/A
  capacities.[N].hyperinstance_group_id
    string    **Definition**: Hyper instance group ID.
    **Default Value**: N/A
  capacities.[N].hyperinstance_group_name
    string    **Definition**: Name of a hyperinstance group.
    **Default Value**: N/A
  capacities.[N].hyperinstance_cluster_id
    string    **Definition**: Supernode cluster ID.
    **Default Value**: N/A
  capacities.[N].resource_flavor
    string    **Definition**: Flavor name.
    **Default Value**: N/A
  capacities.[N].is_sold_out
    boolean    **Definition**: Specifies whether it is sold out.
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacities": [
    {
      "availability_zone": "cn-north-7c",
      "hyperinstance_cluster_id": "39ce0093-54f7-11f1-b667-0255ac100069",
      "hyperinstance_group_id": "group-001",
      "hyperinstance_group_name": "test-group-1",
      "is_sold_out": false,
      "resource_flavor": "test.modelarts.vm.cpu.8ud.s7.small.11"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
