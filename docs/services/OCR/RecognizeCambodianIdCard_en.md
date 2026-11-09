# RecognizeCambodianIdCard

Cambodian ID Card detects and extracts text from images of Cambodia-issued ID cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/cambodian-idcard`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-3#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --detect_blocking_within_border
    optional    boolean    body    Whether to return the alarm result for blocked ID cards within their borders. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_blur
    optional    boolean    body    Whether to return the alarm result for blurry ID cards. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_border_integrity
    optional    boolean    body    Whether to return the alarm result for ID card border integrity. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_glare
    optional    boolean    body    Whether to return the alarm result for glaring ID cards. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_reproduce
    optional    boolean    body    Whether an alarm is generated when a recaptured ID card image is detected. The options are:
     - true: An alarm is generated when a recaptured ID card image is detected.
     - false: No alarm is generated when a recaptured ID card image is detected.
  --detect_tampering
    optional    boolean    body    Whether to return the alarm result for whether the portrait on the ID card has been tampered with. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
    The alarm function does not work if the ID card image has undergone minor edits using a photo editing software.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --return_adjusted_image
    optional    boolean    body    Whether to return the Base64 encoded string of the original ID card image.
    - true: Return the Base64 encoded string.
    - false: Do not return the Base64 encoded string.
  --return_idcard_type
    optional    boolean    body    Whether to return the ID card type. Value options are as follows:
    - true: The ID card type will be returned, indicating that the ID card is the original ID card or copy of the original ID card.
    - false: The ID card type will not be returned.
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait. Value options are as follows:
    - true: The Base64 code of the portrait on the ID card will be returned.
    - false: The Base64 code of the portrait on the ID card will not be returned.
    If this parameter is not specified, false is used by default. In this case, the Base64 code of the portrait on the ID card will not be returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the portrait on the travel permit. Value options are as follows:
    - true: The location of the portrait on the ID card will be returned.
    - false: The location of the portrait on the ID card will not be returned.
    If this parameter is not specified, false is used by default. In this case, the location of the portrait on the ID card will not be returned.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeCambodianIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeCambodianIdCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_blocking_within_border": true,
    "detect_blur": true,
    "detect_border_integrity": true,
    "detect_glare": true,
    "detect_reproduce": true,
    "detect_tampering": true,
    "image": "string",
    "return_adjusted_image": true,
    "return_idcard_type": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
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
hcloud OCR RecognizeCambodianIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.id_number
    string    ID card number
  result.name_kh
    string    Khmer name
  result.name_en
    string    Name in English
  result.birth_date
    string    Date of birth
  result.sex
    string    Gender
  result.height
    string    Height
  result.birth_place
    string    Place of birth
  result.address
    string    Addresses, separated by spaces
  result.issue_date
    string    Date of issue
  result.expiry_date
    string    Date of expiry
  result.description
    string    Personal features in the image
  result.machine_code1
    string    Machine code in the first line
  result.machine_code2
    string    Machine code in the second line
  result.machine_code3
    string    Machine code in the third line
  result.portrait_image
    string    Base64 code of the portrait.
    This parameter is available only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the portrait on the original image
  result.idcard_type
    string    ID card type. This parameter is available only when idcard_type is set to true. Value options are as follows:
    - normal: original ID card
    - copy: copy of the ID card
  result.adjusted_image
    string    Base64 encoded string of the original ID card image.
    This parameter is returned only when "return_adjusted_image" is set to "true".
  result.detect_border_integrity_result
    boolean    Whether ID card borders are complete. "true": The borders are incomplete. "false": The borders are complete. This parameter is returned only when "detect_border_integrity" is set to "true".
  result.detect_blocking_within_border_result
    boolean    Whether the ID card is blocked within its borders. "true": The ID card is blocked within its borders. "false": The ID card is not blocked within its borders. This parameter is returned only when "detect_blocking_within_border" is set to "true".
  result.detect_blur_result
    boolean    Whether the ID card image is blurry. "true": The image is blurry. "false": The image is clear. This parameter is returned only when "detect_blur" is set to "true".
  result.detect_glare_result
    boolean    Alarm result for glaring ID cards. "true": The ID card is glaring. "false": The ID card is not glaring. This parameter is returned only when "detect_glare" is set to "true".
  result.detect_tampering_result
    boolean    Alarm result for whether the portrait on the ID card has been tampered with. "true": The portrait has been tampered with. "false": The portrait has not been tampered with. This parameter is returned only when "detect_tampering" is set to "true".
  result.detect_reproduce_result
    boolean    Whether the ID card image is recaptured. The value true indicates that the ID card image is recaptured, and the value false indicates that the ID card image is not recaptured. This parameter is returned only when detect_reproduce is set to true.
  result.score_info.idcard_type_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the ID card is a copy, while a value of 50 or less indicates it is the original. The closer the value is to 99, the more likely it is a copy, and the closer it is to 0, the more likely it is the original.
    This parameter is returned only when "return_idcard_type" is set to "true".
  result.score_info.border_integrity_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the borders are incomplete, while a value of 50 or less indicates the borders are complete. The closer the value is to 99, the more likely the borders are incomplete, and the closer it is to 0, the more likely the borders are complete.
    This parameter is returned only when "detect_border_integrity" is set to "true".
  result.score_info.blocking_within_border_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the ID card is blocked within its borders, while a value of 50 or less indicates the ID card is not blocked within its borders. The closer the value is to 99, the more likely the ID card is blocked within its borders, and the closer it is to 0, the more likely the ID card is not blocked within its borders.
    This parameter is returned only when "detect_blocking_within_border" is set to "true".
  result.score_info.blur_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the ID card is blurry, while a value of 50 or less indicates the ID card is clear. The closer the value is to 99, the more likely the ID card is blurry, and the closer it is to 0, the more likely the ID card is clear.
    This parameter is returned only when "detect_blur" is set to "true".
  result.score_info.glare_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the ID card is glaring, while a value of 50 or less indicates the ID card is not glaring. The closer the value is to 99, the more likely the ID card is glaring, and the closer it is to 0, the more likely the ID card is not glaring.
    This parameter is returned only when "detect_glare" is set to "true".
  result.score_info.tampering_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the portrait on the ID card is tampered with, while a value of 50 or less indicates the portrait is not tampered with. The closer the value is to 99, the more likely the portrait is tampered with, and the closer it is to 0, the more likely the ID card is not tampered with.
    This parameter is returned only when "detect_tampering" is set to "true".
  result.score_info.reproduce_score
    integer    Alarm score. The value range of this parameter is [0, 99]. If the value is greater than 50, the ID card image is recaptured, while a value of 50 or less indicates the ID card image is not recaptured. The closer the value is to 99, the more likely the ID card image is recaptured, and the closer it is to 0, the more likely the ID card image is not recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.confidence
    object    Confidence of related fields. A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "XXXXX",
    "adjusted_image": "/9j/4AAQSkZJRgABAQAAAQ...",
    "birth_date": "១០.០៧.១៩៩៩",
    "birth_place": "XXXXX",
    "confidence": {
      "address": 0.91185,
      "birth_date": 0.7749,
      "birth_place": 0.8282,
      "description": 0.9091,
      "expiry_date": 0.7983,
      "height": 0.8216,
      "id_number": 0.8345,
      "idcard_type": 0.998,
      "issue_date": 0.7509,
      "machine_code1": 0.9047,
      "machine_code2": 0.9292,
      "machine_code3": 0.898,
      "name_en": 0.7191,
      "name_kh": 0.8721,
      "sex": 0.8216
    },
    "description": "XXXXXX",
    "detect_blocking_within_border_result": false,
    "detect_blur_result": false,
    "detect_border_integrity_result": false,
    "detect_glare_result": false,
    "detect_reproduce_result": false,
    "detect_tampering_result": false,
    "expiry_date": "១៤.១២.២០២៥",
    "height": "១៥៨ ស.ម",
    "id_number": "XXXXX",
    "idcard_type": "normal",
    "issue_date": "១៥.១២.២០១៥",
    "machine_code1": "IDKHM040XXXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "machine_code2": "990XXX2F25XXXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c2",
    "machine_code3": "YOENG\u003c\u003cTHXXXXX\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "name_en": "YOENG THXXXXX",
    "name_kh": "យឹXXXXX",
    "portrait_image": "/9j/4AA….",
    "portrait_location": [
      [
        53,
        341
      ],
      [
        185,
        340
      ],
      [
        179,
        504
      ],
      [
        42,
        505
      ]
    ],
    "score_info": {
      "blocking_within_border_score": 2,
      "blur_score": 42,
      "border_integrity_score": 0,
      "glare_score": 0,
      "idcard_type_score": 0,
      "reproduce_score": 0,
      "tampering_score": 0
    },
    "sex": "ស្រី"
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
