# ListWorkloadQueue

This API is used to query resource pools.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/workload/queues`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --logical_cluster_name
    optional    string    query    Logical cluster name. This parameter is mandatory in logical cluster mode.
```

## Examples

```bash
hcloud DWS ListWorkloadQueue --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  queue_list.[N].queue_name
    string    Resource pool name.
  queue_list.[N].queue_resources.[N].resource_name
    string    Resource name
  queue_list.[N].queue_resources.[N].resource_value
    integer    Resource attribute value
  queue_list.[N].queue_resources.[N].value_unit
    string    Resource attribute unit
  queue_list.[N].queue_resources.[N].resource_description
    string    Additional resource description
  workload_queue_name_list.[N]
    array<string>    Resource pool name queue
  workload_res_code
    integer    Resource pool queue query return code
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "queue_list": [
    {
      "queue_name": "test",
      "queue_resources": [
        {
          "resource_name": "cpu",
          "resource_value": 5
        },
        {
          "resource_name": "cpu_limit",
          "resource_value": 0
        },
        {
          "resource_name": "memory",
          "resource_value": 0
        },
        {
          "resource_name": "concurrency",
          "resource_value": 10
        },
        {
          "resource_name": "shortQueryConcurrencyNum",
          "resource_value": -1
        }
      ]
    }
  ],
  "workload_queue_name_list": [
    "test"
  ],
  "workload_res_code": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
