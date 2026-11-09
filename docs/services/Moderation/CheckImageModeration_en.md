# CheckImageModeration

This API is used to check whether an image contains sensitive information (such as pornographic and terrorism-related content).

- Service: Moderation (Moderation)
- API Version: v3
- Request: `POST /v3/{{project_id}}/moderation/image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --biz_type
    optional    string    body    User-defined audit policy name, which can be configured on the console. If biz_type is transferred in the request, biz_type is used first. If biz_type is not transferred, event_type and categories are mandatory.
  --categories.[N]
    optional    array<string>    body    Detection scenarios. The following detection scenarios are supported:
      - **terrorism**: detection of terrorism-related elements
      - **porn**: detection of pornographic elements
      - **politics**: political information
      - **image_text**: image text
      You can set the parameter to the preceding values to detect the corresponding elements.
      The number of detection times for each scenario is collected independently.
  --event_type
    optional    string    body    Event type.The options are as follows:
      - **head_image**: avatar
      - **album**: album
      - **dynamic**: story
      - **article**: post
      - **comment**: comments
      - **room_cover**: room cover
      - **group_message**: group chat image
      - **message**: private chat image
      - **product**: product image
  --image
    optional    string    body    Set either this parameter or **url**. This parameter specifies the Base64 string converted from the image. The size of the Base64-encoded image cannot exceed 10 MB. The JPG, PNG, JPEG, WEBP, GIF, TIFF, TIF, and HEIF formats are supported.
  --image_text_config.black_glossary_names.[N]
    optional    array<string>    body    Custom blacklist dictionaries used for detection
  --image_text_config.white_glossary_names.[N]
    optional    array<string>    body    Custom whitelist dictionaries used for detection
  --language
    optional    string    body    You can specify the language type of the text in the image. The options are as follows: 
    - **zh**: Chinese 
    - **en**: English
  --url
    optional    string    body    Image URL. Set either this parameter or **image**.
    HTTP/HTTPS URLs are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Moderation CheckImageModeration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Moderation CheckImageModeration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "biz_type": "test_type",
    "categories": [
      {}
    ],
    "event_type": "comment",
    "image": "/9j/4QO3RXhpZgAATU0AKgAAAAgADQEDAAMAAAABAAYAAAEBAAQAAAABAAAKawEPAAIAAAAFAAAAqgESAAMAAAABAAAAAAEyAAIAAAAUAAAArwEbAAUAAAABAAAAwwEaAAUAAAABAAAAywEAAAQAAAABAAAH0AEQAAIAAAAIAAAA0wExAAIAAAAcAAAA2wITAAMAAAABAAIAAIdpAAQAAAABAAAA9wEoAAMAAAABAAIAAAAAAABPUFBPADIwMTk6MDg6MjAgMTE6NDM6NTUAAAAASAAAAAEAAABIAAAAAU9QUE8gQTkATWVkaWFUZWsgQ2FtZXJhIEFwcGxpY2F0aW9uAAAbkAAAAgAAAAUAAAJBkgQACgAA",
    "image_text_config": {
      "black_glossary_names": [
        {}
      ],
      "white_glossary_names": [
        {}
      ]
    },
    "language": "zh",
    "url": "http://xxxxxx.com/qweqeqeqzzxfdwef.jpg"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Moderation CheckImageModeration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique ID of the request, which is used for troubleshooting. You are advised to save the ID.
  result.suggestion
    string    Text detection result
    
    - **block**: The text contains sensitive information and fails to pass the check.
    
    - **pass**: The text does not contain sensitive information and passes the check.
    
    - **review**: A manual review is required.
  result.category
    string    Level-1 label of the detection result. The following categories are supported:
      - **politics**: political information
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **image_text**: image text
  result.details.[N].suggestion
    string    Image detection result
     - **block**: The image contains sensitive information and fails to pass the check.
     - **pass**: The image does not contain sensitive information and passes the check.
     - **review**: A manual review is required.
  result.details.[N].category
    string    Level-1 label of the detection result
    The following categories are supported:
      - **terrorism**: terrorism-related information
      - **porn**: pornographic information
      - **image_text**: image text
      - **politics**: political information
  result.details.[N].confidence
    number    Confidence level. The value ranges from 0 to 1. A larger value indicates a higher confidence level.
  result.details.[N].face_location.top_left_x
    integer    Horizontal coordinate of the upper left corner of detected face
  result.details.[N].face_location.top_left_y
    integer    Vertical coordinate of the upper left corner of detected face
  result.details.[N].face_location.bottom_right_x
    integer    Horizontal coordinate of the lower right corner of detected face
  result.details.[N].face_location.bottom_right_y
    integer    Vertical coordinate of the lower right corner of detected face
  result.details.[N].qr_location.top_left_x
    integer    Horizontal coordinate of the upper left corner of the detected QR code
  result.details.[N].qr_location.top_left_y
    integer    Vertical coordinate of the upper left corner of the detected QR code
  result.details.[N].qr_location.bottom_right_x
    integer    Horizontal coordinate of the lower right corner of the detected QR code
  result.details.[N].qr_location.bottom_right_y
    integer    Vertical coordinate of the lower right corner of the detected QR code
  result.details.[N].qr_content
    string    Link to the QR code in the image. This parameter is available when the value of request parameter **categories** contains **image_text**.
  result.details.[N].segments.[N].segment
    string    Hit risk segment
  result.details.[N].segments.[N].glossary_name
    string    Name of the hit custom word dictionary.
    This field is returned only when a custom word dictionary is hit.
  result.details.[N].label
    string    Detected label
  result.ocr_text
    string    Detected text. This field is available only when **category** is set to **image_text** and text is detected.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "53f9719c3730d1169e47403d5c8a9473",
  "result": {
    "category": "porn",
    "details": [
      {
        "category": "porn",
        "confidence": 0.9934315,
        "label": "sexy_female",
        "suggestion": "review"
      },
      {
        "category": "porn",
        "confidence": 0.99798274,
        "label": "intimacy",
        "suggestion": "review"
      }
    ],
    "suggestion": "review"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0402",
  "error_msg": "The image format is not supported."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
