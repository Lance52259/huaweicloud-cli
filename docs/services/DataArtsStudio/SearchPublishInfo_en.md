# SearchPublishInfo

This API is used to query the API publishing messages in different clusters.
After an API operation (such as debugging and registration) is performed in a cluster, API publishing messages are generated.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apis/{{api_id}}/publish-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
```

## Examples

1. Run `hcloud DataArtsStudio SearchPublishInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio SearchPublishInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud DataArtsStudio SearchPublishInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  publish_messages.[N].id
    string    Publish ID
  publish_messages.[N].api_id
    string    API ID
  publish_messages.[N].instance_id
    string    Cluster ID
  publish_messages.[N].instance_name
    string    Cluster name
  publish_messages.[N].api_status
    string    API status
  publish_messages.[N].api_debug
    string    API debugging status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publish_messages": [
    {
      "api_debug": "API_DEBUG_WAITING",
      "api_id": "47046fe7830c1be77cb0dc23bd86afa5",
      "api_status": "API_STATUS_CREATED",
      "id": "343a6d4c0ad108376ebd060c9c33cc33",
      "instance_id": "c2e27497562ed193583378e052248003",
      "instance_name": "cluster_test_001"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
