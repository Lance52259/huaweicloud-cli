# AddClusterToAvailableZone

Add a specified cluster to an AZ.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcserviceaccess/clusters`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --available_zone_id
    required    string    query    Indicates the AZ ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --cluster_res_ids.[N]
    required    array<string>    body    Indicates the list ID of cluster that are not associated with AZs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "cluster_res_ids": [
      {}
    ]
  },
  "query": {
    "available_zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS AddClusterToAvailableZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## Common Error Codes

No built-in error code data for this service.
