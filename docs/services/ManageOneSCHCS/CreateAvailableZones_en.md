# CreateAvailableZones

Create an AZ in a resource pool.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --cluster_res_ids.[N]
    required    array<string>    body    Indicates the list ID of cluster.
  --global_name
    required    string    body    Indicates the global name of AZ.The value can contain 1 to 32 characters. Only Chinese characters, letters, hyphens (-), underscores (_), left bracket((), right bracket()) and periods (.).
  --name
    required    string    body    Indicates the AZ name. The value can contain 1 to 32 characters. Only Chinese characters, letters, hyphens (-), underscores (_), left bracket((), right bracket()) and periods (.).
  --manager
    optional    boolean    body    Indicates whether the AZ is manage-az.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateAvailableZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateAvailableZones --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster_res_ids": [
      {}
    ],
    "global_name": "value",
    "manager": true,
    "name": "value"
  },
  "query": {
    "cloud_infra_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "123456"
}
```

## Common Error Codes

No built-in error code data for this service.
