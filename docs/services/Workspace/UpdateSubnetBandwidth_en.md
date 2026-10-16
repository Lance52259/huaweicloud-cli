# UpdateSubnetBandwidth

Modifies Workspace bandwidth.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_id
    required    string    path    Workspace bandwidth ID.
  --bandwidth_name
    optional    string    body    Workspace bandwidth name.
  --bandwidth_size
    optional    integer    body    Workspace bandwidth size.
  --charge_mode
    optional    string    body    Billing mode.
    - **wks_bandwidth**: billed by bandwidth
    - **free**: free of charge but not supported for yearly/monthly billing
    - **wks_traffic**: billed by traffic
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
```

## Examples

1. Run `hcloud Workspace UpdateSubnetBandwidth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSubnetBandwidth --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth_name": "value",
    "bandwidth_size": 1,
    "charge_mode": "value",
    "enterprise_project_id": "value"
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSubnetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "fa9e41e1-1221-47c3-a43c-67a1271e2093"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
