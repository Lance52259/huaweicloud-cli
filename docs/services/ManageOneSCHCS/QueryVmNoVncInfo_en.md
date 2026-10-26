# QueryVmNoVncInfo

Logging in to an ECS in noVNC Mode.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/servers/{{server_id}}/novnc-access-info`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --server_id
    required    string    path    Indicates the ECS ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --cluster_id
    optional    string    query    Indicates the cluster ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryVmNoVncInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryVmNoVncInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "server_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "cluster_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryVmNoVncInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vnc_acess_info_resp": {
    "url": "https://192.168.123.123:123/vnc_auto.html?token=123-123-123-8431-123\u0026type=fusioncompute"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
