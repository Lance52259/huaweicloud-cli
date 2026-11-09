# UploadPlugin

This interface is used to upload plugins from an OBS bucket to the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/upload`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --clusterId
    required    string    path    Specify the cluster ID of the cluster whose name is to be changed.
  --projectId
    required    string    path    Project ID. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
  --bucketName
    required    string    body    -
  --pluginObject
    required    string    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UploadPlugin/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UploadPlugin/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucketName": "string",
    "pluginObject": "string"
  },
  "path": {
    "clusterId": "value",
    "projectId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UploadPlugin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
