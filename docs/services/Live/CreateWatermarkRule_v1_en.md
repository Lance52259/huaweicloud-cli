# CreateWatermarkRule

API for creating a watermark rule. You must create a watermark template first.

- Service: Live (Live)
- API Version: v1
- Request: `POST /v1/{{project_id}}/watermark/rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --domain
    required    string    body    Domain name
  --template_id
    required    string    body    Watermark template ID, which contains only digits, letters, and hyphens (-). The ID is generated when a template is created.
  --app
    optional    string    body    App name. Note: This parameter is optional for Clod Live and mandatory for Media Live.
  --channel_id
    optional    string    body    This parameter is used for OTT. Set this parameter to the channel ID.
  --location.location
    optional    string    body    Watermark position. The options are **TOPLEFT** (upper left), **TOPRIGHT** (upper right), **BOTTOMLEFT** (lower left), **BOTTOMRIGHT** (lower right), and **RANDOM** (random). If **RANDOM** is used, the watermark will randomly appear on the upper left, upper right, lower left, or lower right of the video.
  --location.x_offset
    optional    number    body    Horizontal offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the horizontal offset to the output video width. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  --location.y_offset
    optional    number    body    Vertical offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the vertical offset to the output video height. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  --rule_name
    optional    string    body    Watermark rule name
  --stream
    optional    string    body    Stream name. This parameter is optional for OTT.
  --transcode_template_name
    optional    string    body    This parameter is used for OTT. Set this parameter to the name of the transcoding template corresponding to the channel.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live CreateWatermarkRule/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live CreateWatermarkRule/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app": "string",
    "channel_id": "string",
    "domain": "string",
    "location": {
      "location": "TOPLEFT",
      "x_offset": 0,
      "y_offset": 0
    },
    "rule_name": "string",
    "stream": "string",
    "template_id": "string",
    "transcode_template_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live CreateWatermarkRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  rule_name
    string    Watermark rule name
  template_id
    string    Watermark template ID, which contains only digits, letters, and hyphens (-). The ID is generated when a template is created.
  domain
    string    Domain name
  app
    string    App name. Note: This parameter is optional for Clod Live and mandatory for Media Live.
  stream
    string    Stream name. This parameter is optional for OTT.
  location.location
    string    Watermark position. The options are **TOPLEFT** (upper left), **TOPRIGHT** (upper right), **BOTTOMLEFT** (lower left), **BOTTOMRIGHT** (lower right), and **RANDOM** (random). If **RANDOM** is used, the watermark will randomly appear on the upper left, upper right, lower left, or lower right of the video.
  location.x_offset
    number    Horizontal offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the horizontal offset to the output video width. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  location.y_offset
    number    Vertical offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the vertical offset to the output video height. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  channel_id
    string    This parameter is used for OTT. Set this parameter to the channel ID.
  transcode_template_name
    string    This parameter is used for OTT. Set this parameter to the name of the transcoding template corresponding to the channel.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "app": "string",
  "domain": "string",
  "location": {
    "location": "string",
    "x_offset": 4096,
    "y_offset": 4096
  },
  "rule_name": "string",
  "stream": "string",
  "template_id": "string"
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
