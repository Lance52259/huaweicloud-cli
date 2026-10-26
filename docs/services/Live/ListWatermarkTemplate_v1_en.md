# ListWatermarkTemplate

Queries watermark templates that meet the specified criteria.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/watermark/templates`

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
  --limit
    optional    integer    query    Number of records on each page. The value ranges from 1 to 100 and defaults to **10**.
  --name
    optional    string    query    Watermark template name
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --scene
    optional    string    query    Distinguishes between Media Live and Cloud Live. By default, **cloud_live** (Cloud Live) is queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListWatermarkTemplate/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListWatermarkTemplate/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "scene": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListWatermarkTemplate/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  template_infos.[N].name
    string    Watermark template name
  template_infos.[N].type
    integer    Watermark type. **0**: image; **1**: text; **2**: image and text
  template_infos.[N].description
    string    Template comment
  template_infos.[N].picture_url
    string    Image download path
    Verification rule: An image URL can contain up to 2,048 characters, should be parsed properly, and use the HTTP or HTTPS protocol. (In the OTT scenario, only HTTPS is supported.)
    Image format: The file name extension must be .png, .jpg, .PNG, or .JPG.
  template_infos.[N].width
    number    1) Integer: width of a watermark image, in pixels. The value can be **0** or range from 8 to 4,096.
    2) Decimal: ratio of the watermark width to the output video width. The value range is [0, 1).
    You are advised to set either the width or height, as the other side will automatically adapt to avoid distortion. If both the width and height are set to **0**, the original width and height of the watermark image are used.
    The percentage can contain a maximum of four decimal places. The **width** and **height** must be both in pixels or both in percentage.
  template_infos.[N].height
    number    Watermark image height. Options:
    1) Integer: height of a watermark image, in pixels. The value can be **0** or range from 8 to 4,096.
    2) Decimal: ratio of the watermark height to the output video height. The value range is [0, 1).
    You are advised to set either the width or height, as the other side will automatically adapt to avoid distortion. If both the width and height are set to **0**, the original width and height of the watermark image are used.
    The percentage can contain a maximum of four decimal places. The **width** and **height** must be both in pixels or both in percentage.
  template_infos.[N].location.location
    string    Watermark position. The options are **TOPLEFT** (upper left), **TOPRIGHT** (upper right), **BOTTOMLEFT** (lower left), **BOTTOMRIGHT** (lower right), and **RANDOM** (random). If **RANDOM** is used, the watermark will randomly appear on the upper left, upper right, lower left, or lower right of the video.
  template_infos.[N].location.x_offset
    number    Horizontal offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the horizontal offset to the output video width. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  template_infos.[N].location.y_offset
    number    Vertical offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the vertical offset to the output video height. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  template_infos.[N].text.format
    string    Watermark text content, which contains 1 to 64 characters.
    This parameter is mandatory when **type** is set to **1** or **2** and is optional when **type** is set to **0**.
  template_infos.[N].text.font_color
    string    Parameter verification: The first character is #, and the number of other characters is 6 or 8. Characters can contain digits (0–9), uppercase letters (A–F), and lowercase letters (a–f). [Verification is mandatory. If the verification fails, information will be displayed in white.]
  template_infos.[N].text.font_size
    integer    Font size
  template_infos.[N].text.font
    string    Font. The default value is empty. The options are **harmonyRegular** and **douyu2.0**.
  template_infos.[N].text.time_zone
    string    Time zone. [The value ranges from UTC-1200 to UTC+1200. The first three characters are UTC, the fourth character is + or -, the fifth and sixth characters indicate the hour, and the seventh and eighth characters are fixed to 00.]
  template_infos.[N].text.shadow_color
    string    The default value is none. Parameter verification: The first character is #, and the number of other characters is 6 or 8. Characters can contain digits (0–9), uppercase letters (A–F), and lowercase letters (a–f). [Verification is mandatory. If the verification fails, information will be displayed in black.]
  template_infos.[N].text.location.location
    string    Watermark position. The options are **TOPLEFT** (upper left), **TOPRIGHT** (upper right), **BOTTOMLEFT** (lower left), **BOTTOMRIGHT** (lower right), and **RANDOM** (random). If **RANDOM** is used, the watermark will randomly appear on the upper left, upper right, lower left, or lower right of the video.
  template_infos.[N].text.location.x_offset
    number    Horizontal offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the horizontal offset to the output video width. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  template_infos.[N].text.location.y_offset
    number    Vertical offset between the watermark and the output video.
    Options:
    (1) An integer indicates the offset pixel. The value ranges from 1 to 4,096, in pixels.
    (2) A decimal indicates the ratio of the vertical offset to the output video height. The value range is [0, 1).
    The percentage can contain a maximum of four decimal places.
  template_infos.[N].scene
    string    Service attribute. **cloud_live**: Cloud Live (default); **media_live**: Media Live (cannot be modified)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "template_infos": [
    {
      "description": "my demo template",
      "height": 0.1,
      "location": {
        "location": "TOPLEFT",
        "x_offset": 20,
        "y_offset": 10
      },
      "name": "MyWatermarkTemplate",
      "picture_url": "http://example.com/picture",
      "type": 0,
      "width": 0.1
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
