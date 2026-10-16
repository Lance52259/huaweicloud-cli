# ListImages

This API is used to obtain the ID of an image that can be upgraded in the current cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/target/{{upgrade_type}}/images`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CSS ListImages/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ListImages/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CSS ListImages/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
