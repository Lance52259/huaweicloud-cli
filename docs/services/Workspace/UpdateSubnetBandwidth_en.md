# UpdateSubnetBandwidth

Modifies Workspace bandwidth.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/bandwidths/{{bandwidth_id}}/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateSubnetBandwidth --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateSubnetBandwidth --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_name": "string",
    "bandwidth_size": 0,
    "charge_mode": "string",
    "enterprise_project_id": "string"
  },
  "path": {
    "bandwidth_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateSubnetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
