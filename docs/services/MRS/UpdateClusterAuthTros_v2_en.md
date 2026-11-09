# UpdateClusterAuthTros

Enable/Disable cluster interface authorization

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/manager-auth`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --auth_type
    required    number    body    0 indicates the normal authorization for the cluster interface authorization
  --enable
    required    boolean    body    Operation cluster interface authorization to enable or disable
  --expire_time
    optional    number    body    Configured when enable is set to true, indicating the authorization expiration time.If this value is not provided, the default authorization time is set to a week
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS UpdateClusterAuthTros/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateClusterAuthTros/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auth_type": 0,
    "enable": true,
    "expire_time": 1765964423193
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS UpdateClusterAuthTros/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
