# AddWorkloadQueue

This API is used to add a resource pool.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --workload_queue.workload_queue_name
    required    string    body    Resource pool name.
  --workload_queue.workload_resource_item_list.[N].resource_name
    required    string    body    Resource name.
  --workload_queue.workload_resource_item_list.[N].resource_value
    required    integer    body    Resource attribute value.
  --workload_queue.logical_cluster_name
    optional    string    body    Logical cluster name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS AddWorkloadQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS AddWorkloadQueue --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "workload_queue": {
      "logical_cluster_name": "string",
      "workload_queue_name": "queue1",
      "workload_resource_item_list": [
        {
          "resource_name": "string",
          "resource_value": 0
        }
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS AddWorkloadQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  workload_res_code
    integer    Response code
  workload_res_str
    string    Response message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workload_res_code": 0,
  "workload_res_str": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
