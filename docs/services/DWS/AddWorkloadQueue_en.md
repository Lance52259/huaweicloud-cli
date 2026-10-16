# AddWorkloadQueue

This API is used to add a resource pool.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DWS AddWorkloadQueue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS AddWorkloadQueue --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "workload_queue": {
      "logical_cluster_name": "value",
      "workload_queue_name": "value",
      "workload_resource_item_list": [
        {
          "resource_name": "value",
          "resource_value": 1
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

```bash
hcloud DWS AddWorkloadQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
