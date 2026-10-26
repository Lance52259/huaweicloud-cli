# DeleteNetwork

Delete a network based on the network ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/orchestration/v3.0/fcvpc/networks/{{id}}`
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
  --id
    required    string    path    Indicates the network ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --vpc_id
    required    string    query    Indicates the VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS DeleteNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS DeleteNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS DeleteNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
