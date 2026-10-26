# ListWatermarkTemplate

Queries watermark templates

- Service: VOD (VOD)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/template/watermark`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --id
    optional    array<string>    query    Watermark template ID. A maximum of 10 IDs can be configured at a time.
  --page
    optional    integer    query    Page number.
    
    This parameter defaults to 0. This parameter is invalid when id is specified.
  --size
    optional    integer    query    Number of records on each page.
    
    The value defaults to 10 and ranges from 1 to 100. This parameter is invalid when id is specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD ListWatermarkTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD ListWatermarkTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "id": [
      "value1"
    ],
    "page": 1,
    "size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD ListWatermarkTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].name
    string    Watermark template name
  templates.[N].id
    string    Watermark template configuration ID
  templates.[N].status
    integer    Status
    
    Possible values:
    - 0: disabled
    - 1: enabled
  templates.[N].dx
    string    Horizontal offset between the watermark and the output video
    
    The default value is 0.
  templates.[N].dy
    string    Vertical offset between the watermark and the output video
    
    The default value is 0.
  templates.[N].position
    string    Watermark position
  templates.[N].width
    string    Watermark image width
  templates.[N].height
    string    Watermark image height
  templates.[N].create_time
    string    Creation time
  templates.[N].image_url
    string    URL for downloading a watermark image
  templates.[N].type
    string    Watermark image format
  templates.[N].watermark_type
    string    Watermark type, which can only be set to **Image**.
  templates.[N].image_process
    string    This parameter is used when **type** is set to **Image**.
    
    Possible values:
    - Original: Only simple scaling is performed.
    - Transparent: The background color is transparent.
    - Grayed: The color image turns gray.
  templates.[N].timeline_start
    string    Watermark start time, which is used together with **timeline_duration**
    Value range: [0, END). END indicates the video end time.
    Unit: second
  templates.[N].timeline_duration
    string    Watermark duration, which is used together with "timeline_start"
    Value range: (0, END - start time]. END indicates the video end time.
    Unit: second
    Default value: END
  total
    integer    Total number of templates
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "templates": [
    {
      "create_time": "20210204092325",
      "dx": "0.05",
      "dy": "0.05",
      "height": null,
      "id": "2305739f855413a84af9e6ad6ebb21be",
      "image_process": "TRANSPARENT",
      "image_url": "https://103-cn-north-4.cdn-vod.huaweicloud.com/05ab5cef408026f22f62c018de60cf2e/watermark/2305739f855413a84af9e6ad6ebb21be.png",
      "name": "test",
      "position": "TOPRIGHT",
      "status": 0,
      "timeline_duration": null,
      "timeline_start": null,
      "type": "PNG",
      "watermark_type": "IMAGE",
      "width": "0.12"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
