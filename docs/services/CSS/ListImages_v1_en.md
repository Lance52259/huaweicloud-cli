# ListImages

This API is used to obtain the ID of an image that can be upgraded in the current cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/target/{{upgrade_type}}/images`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster to be upgraded.
  --upgrade_type
    required    string    path    Version type:
    - **same**: upgrade to the same version
    - **cross**: upgrade to a different version
  --limit
    optional    string    query    Number of displayed items on each page, the default value is 10.
  --offset
    optional    string    query    The start value of the query, default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS ListImages/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ListImages/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "upgrade_type": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS ListImages/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  needUploadUpgradePlugin
    boolean    Whether to upload the plug-in of the target version.
  imageInfoList.[N].id
    string    ID of an image that can be upgraded.
  imageInfoList.[N].displayName
    string    Name of an image that can be upgraded.
  imageInfoList.[N].imageDesc
    string    Image description.
  imageInfoList.[N].datastoreType
    string    Image engine type.
  imageInfoList.[N].datastoreVersion
    string    Image engine version.
  imageInfoList.[N].priority
    integer    Priority.
  totalSize
    integer    Number of target images.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
