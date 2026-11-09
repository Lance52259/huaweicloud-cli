# ApplyDesktopsInternet

Enable the desktop Internet access function.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/eips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_size
    required    integer    body    Specifies the bandwidth size in Mbit/s. The value ranges from 1 Mbit/s to 2000 Mbit/s by default. (The specific range may vary by region. You can see the available bandwidth range on the management console.)
  --eip_charge_mode
    required    string    body    EIP bandwidth billing mode
    - TRAFFIC: billed by traffic
    - BANDWIDTH: billed by bandwidth
  --eip_type
    required    string    body    For details about the supported types, see types supported by the eip service. You can call the API (https://support.huaweicloud.com/api-eip/ShowPublicIpType.html) for query.
  --count
    optional    integer    body    Number of EIPs to be purchased. This parameter is mandatory when **desktop_ids** is empty. This parameter is valid when EIPs are purchased separately.
  --desktop_ids.[N]
    optional    array<string>    body    IDs of desktops for which the Internet access function is to be enabled.
  --enterprise_project_id
    optional    string    body    Enterprise project ID, which is **0** by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ApplyDesktopsInternet --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ApplyDesktopsInternet --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bandwidth_size": 0,
    "count": 0,
    "desktop_ids": [
      {}
    ],
    "eip_charge_mode": "TRAFFIC",
    "eip_type": "string",
    "enterprise_project_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ApplyDesktopsInternet --cli-profile=profileName --cli-jsonInput=request.json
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
