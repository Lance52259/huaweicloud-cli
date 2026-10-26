# SynFCNetwork

Synchronize an internal network.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/networks/sync`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region
    required    string    header    Indicates the region.
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --network_id
    required    string    body    Indicates the Network ID.
  --vpc_id
    required    string    body    Indicates the VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS SynFCNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS SynFCNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "network_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS SynFCNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
