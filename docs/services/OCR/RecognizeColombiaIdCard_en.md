# RecognizeColombiaIdCard

This API detects and extracts text from images of Colombia-issued identity cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/colombia-id-card`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain an enterprise project ID, log in to the [Enterprise Project Management Service](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
    For details about how to create an enterprise project, see the user guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network: HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the images to be detected reside is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

```bash
hcloud OCR RecognizeColombiaIdCard --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.side
    string    Whether the front or back of the ID card is displayed. The options are:
    - front: front side
    - back: back side
  result.number
    string    Card number. This parameter is returned when side is set to front.
  result.name
    string    Name. This parameter is returned when side is set to front.
  result.last_name
    string    Last name. This parameter is returned when side is set to front.
  result.birth_date
    string    Date of birth
  result.birth_place
    string    Place of birth
  result.gender
    string    Gender
  result.blood_type
    string    Blood type
  result.issue_date
    string    Date of issue
  result.issue_authority
    string    Issuing authority
  result.height
    string    Height
  result.citizen_code1
    string    Citizen code one
  result.citizen_code2
    string    Citizen code two
  result.citizen_code3
    string    Citizen code three
  result.confidence.{*}
    number    Confidence of related fields. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "confidence": {
      "last_name": 0.9959,
      "name": 0.9969,
      "number": 0.9888
    },
    "last_name": "SANCHxxxx",
    "name": "VALENxxx",
    "number": "1.039xxxx",
    "side": "front"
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
