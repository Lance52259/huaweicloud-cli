# ListThumbnailInfo

## Typical Scenarios ##
  This API is used to query the list of snapshot tasks.

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1/{{project_id}}/asset/thumbnails`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id
    optional    string    query    ID of the media asset to be snapshotted. Only one media asset is supported.
  --limit
    optional    integer    query    Number of records on one page.
  --offset
    optional    integer    query    Query offset.
  --task_id
    optional    string    query    Snapshot task ID. Only one task can be queried.
```

## Examples

1. Run `hcloud VOD ListThumbnailInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListThumbnailInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_id": "value",
    "limit": 1,
    "offset": 1,
    "task_id": "value"
  }
}
```

```bash
hcloud VOD ListThumbnailInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of snapshots.
  thumbnails.[N].task_id
    string    Snapshot task ID.
  thumbnails.[N].thumbnail_para.type
    string    Snapshot capturing mode
    
    Possible values:
    - time: Snapshots are captured by interval.
    - dots: Snapshots are captured at a specified time point.
    - quantity: Snapshots are captured based on the specified quantity and video duration.
  thumbnails.[N].thumbnail_para.quantity
    integer    This parameter is mandatory when **type** is set to **quantity**. Snapshots are captured based on the specified quantity and video duration.
    
    Value range: an integer between 1 and 10
  thumbnails.[N].thumbnail_para.quantity_time
    integer    This parameter is optional when **type** is set to **quantity**. Snapshots are captured based on the specified quantity at a specified interval.
    
    Value range: an integer between 0 and 2,147,483,647
  thumbnails.[N].thumbnail_para.time
    integer    This parameter is mandatory when **type** is set to time. Interval for sampling
    
    Value range: an integer between 1 and 12
    
    Unit: second
  thumbnails.[N].thumbnail_para.dots.[N]
    array<integer>    This parameter is mandatory when **type** is set to dots. Array of time points when a snapshot is taken. '
  thumbnails.[N].thumbnail_para.cover_position
    integer    The value indicates which snapshot is specified as the thumbnail.
    
    Default value: 1
  thumbnails.[N].thumbnail_para.format
    integer    Snapshot file format
    
    Possible values:
    - 1: jpg
    
    Default value: 1
  thumbnails.[N].thumbnail_para.aspect_ratio
    integer    Aspect ratio
    
    Possible values:
    - 0: adaptive (the original aspect ratio is retained)
    - 1: 16:9
    
    Default value: 0
  thumbnails.[N].thumbnail_para.max_length
    integer    The longest side of a snapshot.
    
    Unit: pixel
    
    The width of the snapshot is scaled proportionally with the longest side and input video pixel.
  thumbnails.[N].thumbnail_count
    integer    Number of video snapshots.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "thumbnails": [
    "string"
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
