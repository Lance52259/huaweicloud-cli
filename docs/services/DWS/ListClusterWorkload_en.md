# ListClusterWorkload

This API is used to query the status of the resource management switch.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/workload`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
```

## Examples

```bash
hcloud DWS ListClusterWorkload --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  workload_res_code
    integer    Result status code.
  workload_res_str
    string    Result description.
  workload_status.workload_switch
    string    Switch.
    - on: enabled
    - off: disabled
  workload_status.max_concurrency_num
    integer    Maximum concurrency.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workload_res_code": 0,
  "workload_res_str": "Success get workload manager status.",
  "workload_status": {
    "max_concurrency_num": 60,
    "workload_switch": "on"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
