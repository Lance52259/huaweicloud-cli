# RecognizeAutoIdDocClassification

Classifies nine types of ID documents and detects alarms, with results returned in JSON format. Supported document types include Peru ID card, Cambodian ID card, Hong Kong ID card, Macao ID card, Myanmar ID card, Myanmar driver's license, Thai ID card, passport, and Chinese ID card.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/auto-id-doc-classification`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain the enterprise project ID, log in to the [Enterprise Project Management Service] console (https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
    For details about how to create an enterprise project, see the user guide.
    > Note:
    After an enterprise project is created, parameters can be transferred in the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project for that ID.
    - If an enterprise project ID that is in the correct format but does not actually exist is carried, and the OCR service can be used properly, the bills will display the corresponding non-existent enterprise project ID.
    - If no enterprise project ID or an enterprise project ID with incorrect format (such as special characters) is carried, and the OCR service can be used properly, the bills will be categorized under default.
  --alarm
    optional    boolean    body    Whether to enable the function to detect alarms for ID document images. The default value is false. The options are:
    
    - true: Enable the image alarm function.
    - false: Disable the image alarm function.
  --data
    optional    string    body    Set either this parameter or url.
    
    Base64 encoded string of an image. The file size of a single image after Base64 encoding should not exceed 10 MB. Since files increase in size after Base64 encoding, it is recommended that the original image size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    An example is /9j/4AAQSkZJRgABAg.... If the image data contains an unnecessary prefix, the error "The image format is not supported" is reported.
  --url
    optional    string    body    Set either this parameter or data.
    
    The file size of a single image after Base64 encoding should not exceed 10 MB. Since files increase in size after Base64 encoding, it is recommended that the original file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required, including service, temporary, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS] (https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeAutoIdDocClassification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeAutoIdDocClassification --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm": true,
    "data": "string",
    "url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeAutoIdDocClassification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    ID document type. Supported types are listed in Table 1.
     **Table 1 Supported ID document types
    | ID Document Type | Description |
    | ---------------------- | ------------------------ |
    | peru_id_card | Peru ID card |
    | cambodian_id_card | Cambodian ID card |
    | hongkong_id_card | Hong Kong ID card |
    | macao_id_card | Macao ID card |
    | myanmar_driver_license | Myanmar driver's license |
    | myanmar_id_card | Myanmar ID card |
    | passport | Passport |
    | thailand_id_card | Thai ID card |
    | id_card | Chinese ID card |
  result.location.[N].[N]
    array<integer>    Area and position of the ID document.
  result.confidence
    number    Confidence of the ID document's position.
  result.alarm_result.detect_blur_result
    boolean    Whether the ID document in the image is blurry. The options are:
    - true: The ID document image is blurry.
    - false: The ID document image is clear.
  result.alarm_result.detect_glare_result
    boolean    Whether the ID document in the image is reflective. The options are:
    - true: The ID document in the image is reflective.
    - false: The ID document in the image is not reflective.
  result.alarm_result.detect_blocking_within_border_result
    boolean    Whether the ID document in the image is blocked within its borders. The options are:
    - true: The ID document in the image is blocked within its borders.
    - false: The ID document in the image is not blocked within its borders.
  result.alarm_result.detect_insufficient_lighting_result
    boolean    Whether the ID document image is too dark. The options are:
    - true: The ID document image is too dark.
    - false: The lighting of the ID document image is normal.
  result.alarm_result.detect_copy_result
    boolean    Whether the ID document in the image is a black-and-white copy of the original. The options are:
    - true: The ID document is a copy.
    - false: The ID document is the original.
  result.alarm_result.detect_border_integrity_result
    boolean    Whether the borders of the ID document in the image are incomplete. The options are:
    - true: The borders are incomplete.
    - false: The borders are complete.
  result.alarm_result.detect_reproduce_result
    boolean    Whether the ID document is recaptured. The options are:
    - true: The ID document is recaptured.
    - false: The ID document is not recaptured.
  result.alarm_confidence.blur_score
    integer    Alarm score for whether the ID document image is blurry. The higher the score, the more likely it is that the ID document image is blurry.
  result.alarm_confidence.glare_score
    integer    Alarm score for whether the ID document image is reflective. The higher the score, the more likely it is that the ID document image is reflective.
  result.alarm_confidence.blocking_within_border_score
    integer    Alarm score for whether the ID document is blocked within its borders. The higher the score, the more likely it is that the ID document is blocked within its borders.
  result.alarm_confidence.insufficient_lighting_score
    integer    Alarm score for whether the ID document image is too dark. The higher the score, the more likely it is that the ID document image is too dark.
  result.alarm_confidence.copy_score
    integer    Alarm score for whether the ID document in the image is a copy of the original. The higher the score, the more likely it is that the ID document is a copy.
  result.alarm_confidence.border_integrity_score
    integer    Alarm score for whether ID document borders are incomplete. The higher the score, the more likely it is that the ID document borders are incomplete.
  result.alarm_confidence.reproduce_score
    integer    Alarm score for whether the ID document in the image is recaptured. The higher the score, the more likely it is that the ID document is recaptured.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "alarm_confidence": {
      "blocking_within_border_score": 0,
      "blur_score": 98,
      "border_integrity_score": 0,
      "copy_score": 0,
      "glare_score": 0,
      "insufficient_lighting_score": 0,
      "reproduce_score": 0
    },
    "alarm_result": {
      "detect_blocking_within_border_result": false,
      "detect_blur_result": true,
      "detect_border_integrity_result": false,
      "detect_copy_result": false,
      "detect_glare_result": false,
      "detect_insufficient_lighting_result": false,
      "detect_reproduce_result": false
    },
    "confidence": 0.979,
    "location": [
      [
        275,
        125
      ],
      [
        860,
        165
      ],
      [
        916,
        634
      ],
      [
        255,
        633
      ]
    ],
    "type": "id_card"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
