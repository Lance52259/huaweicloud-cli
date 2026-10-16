# ListWatermarkRule

Queries watermark rules that meet the specified criteria.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/watermark/rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --app
    optional    string    query    App name for stream push
  --channel_id
    optional    string    query    OTT channel ID
  --domain
    optional    string    query    Ingest domain name
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100 and defaults to **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --stream
    optional    string    query    Enter a transcoding template ID for OTT, and a stream name for Cloud Live.
  --template_id
    optional    string    query    Watermark template ID
```

## Examples

1. Run `hcloud Live ListWatermarkRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListWatermarkRule/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "channel_id": "value",
    "domain": "value",
    "limit": 1,
    "offset": 1,
    "stream": "value",
    "template_id": "value"
  }
}
```

```bash
hcloud Live ListWatermarkRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  rules_infos.[N].rule_name
    string    Watermark rule name
  rules_infos.[N].template_id
    string    Watermark template ID, which contains only digits, letters, and hyphens (-). The ID is generated when a template is created.
  rules_infos.[N].domain
    string    Domain name
  rules_infos.[N].app
    string    App name. Note: This parameter is optional for Clod Live and mandatory for Media Live.
  rules_infos.[N].stream
    string    Stream name. This parameter is optional for OTT.
  rules_infos.[N].location.location
    string    Watermark position. The options are **TOPLEFT** (upper left), **TOPRIGHT** (upper right), **BOTTOMLEFT** (lower left), **BOTTOMRIGHT** (lower right), and **RANDOM** (random). If **RANDOM** is used, the watermark will randomly appear on the upper left, upper right, lower left, or lower right of the video.
  rules_infos.[N].location.x_offset
    number    Horizontal offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the horizontal offset to the output video width. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  rules_infos.[N].location.y_offset
    number    Vertical offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the vertical offset to the output video height. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  rules_infos.[N].channel_id
    string    This parameter is used for OTT. Set this parameter to the channel ID.
  rules_infos.[N].transcode_template_name
    string    This parameter is used for OTT. Set this parameter to the name of the transcoding template corresponding to the channel.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules_infos": [
    {
      "app": "live",
      "domain": "push.example.com",
      "location": {
        "location": "TOPLEFT",
        "x_offset": 20,
        "y_offset": 10
      },
      "stream": "watermarkStream",
      "template_id": "70b76xxxxxx34253880af501cdxxxxxx"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
