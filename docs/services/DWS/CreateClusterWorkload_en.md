# CreateClusterWorkload

This API is used to enable or disable resource management. By default, resource management is enabled for new clusters.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/workload`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --workload_status.max_concurrency_num
    optional    integer    body    Maximum concurrency.
  --workload_status.workload_switch
    optional    string    body    Switch.
    - on: enabled
    - off: disabled
```

## Examples

```bash
hcloud DWS CreateClusterWorkload --cli-profile=profileName --project_id=value --cluster_id=value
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
