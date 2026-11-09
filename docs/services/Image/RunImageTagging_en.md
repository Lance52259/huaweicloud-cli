# RunImageTagging

This API is used to obtain the tags in an image and their confidence scores. Natural images have extensive semantic meanings because one image contains a wide variety of tags. This API can recognize hundreds of scenes and thousands of objects and their properties in natural images, making intelligent album management, picture retrieval and classification, and scene- or object-based advertising more intuitive.

- Service: Image (Image)
- API Version: v2
- Request: `POST /v2/{{project_id}}/image/tagging`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image
    optional    string    body    Configure either this parameter or **url**. This parameter specifies the Base64-encoded image data. The size of the image cannot exceed 10 MB. The resolution of the shortest side must be at least 15 pixels and that of the longest side cannot exceed 4,096 pixels. The JPG, PNG, and BMP formats are supported.
  --language
    optional    string    body    Language of the returned tag. The value can be **zh** (Chinese) or **en** (English). The default value is **en**.
  --limit
    optional    integer    body    Maximum number of tags that can be returned. The value ranges from 1 to 150. The default value is **50**.
  --threshold
    optional    number    body    Threshold of the confidence. The value ranges from 0 to 100, and the default value is **60**. The tags whose confidence is lower than the threshold will not be returned.
  --url
    optional    string    body    URL of the image. Configure either this parameter or **image**. Currently, the following URLs are supported: HTTP/HTTPS URLs on the Internet and URLs provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [[Configuring the Access Permission of OBS](https://support.huaweicloud.com/intl/en-us/api-moderation/moderation_03_0020.html)]. The API response time depends on the image download time. If the image download time is too long, an API call failure message is returned. Ensure that the storage service of the image is stable and reliable. You are advised to use Huawei Cloud OBS for storage.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Image RunImageTagging --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Image RunImageTagging --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "/9j/4AAQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKgAAAAgABwESAAMAAAABAAEAAAEaAAUAAAABAAAAYgEbAA...\n",
    "language": "zh",
    "limit": 5,
    "threshold": 1,
    "url": ""
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Image RunImageTagging --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "tags": [
      {
        "confidence": "37.51",
        "i18n_tag": {
          "en": "person"
        },
        "i18n_type": {
          "en": "Human"
        },
        "instances": [
          {
            "bounding_box": {
              "height": 133.32496056189905,
              "top_left_x": 53.134917332575874,
              "top_left_y": 254.21347984900842,
              "width": 117.5866567171537
            },
            "confidence": "92.38"
          }
        ],
        "tag": "Person",
        "type": "Mankind"
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0005",
  "error_msg": "The service does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
