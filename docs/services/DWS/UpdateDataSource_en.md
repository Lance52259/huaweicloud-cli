# UpdateDataSource

This API is used to update a data source.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1.0/{{project_id}}/clusters/{{cluster_id}}/ext-data-sources/{{ext_data_source_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --ext_data_source_id
    required    string    path    Data source ID
  --reconfigure.agency
    optional    string    body    Agency name.
  --reconfigure.reboot
    optional    boolean    body    Whether to reboot.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS UpdateDataSource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateDataSource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "reconfigure": {
      "agency": "string",
      "reboot": false
    }
  },
  "path": {
    "cluster_id": "value",
    "ext_data_source_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS UpdateDataSource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID for updating the data source.
  data_source_id
    string    Data source ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_source_id": "d303f19c-fbd1-4716-ae04-07d1ff358f22",
  "job_id": "2c9081c88418ed420184197c8bc80001"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
