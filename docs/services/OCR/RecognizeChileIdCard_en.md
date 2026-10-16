# RecognizeChileIdCard

Chile ID Card recognizes the text in a Chile ID card image and returns the recognition result in JSON format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/chile-id-card`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=la-south-2#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 4,096 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 4,096 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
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
hcloud OCR RecognizeChileIdCard --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.surname.[N]
    array<string>    Last name
  result.given_name
    string    First name
  result.nationality
    string    Nationality
  result.sex
    string    Gender
  result.birth
    string    Date of birth
  result.issue_date
    string    Date of issue
  result.expiry_date
    string    Date of expiry
  result.document_number
    string    Document number
  result.number
    string    ID number
  result.confidence.surname
    number    Last name confidence
  result.confidence.given_name
    number    First name confidence
  result.confidence.nationality
    number    Nationality confidence
  result.confidence.sex
    number    Gender confidence
  result.confidence.birth
    number    Date of birth confidence
  result.confidence.issue_date
    number    Date of issue confidence
  result.confidence.expiry_date
    number    Date of expiry confidence
  result.confidence.document_number
    number    Document number confidence
  result.confidence.number
    number    ID number confidence
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth": "21 FEB 1982",
    "confidence": {
      "birth": 0.9305,
      "document_number": 0.8181,
      "expiry_date": 0.7757,
      "given_name": 0.8106,
      "issue_date": 0.8518,
      "nationality": 0.7026,
      "number": 0.9528,
      "sex": 0.5879,
      "surname": 0.9584
    },
    "document_number": "100000001",
    "expiry_date": "10 AGO 2023",
    "given_name": "MARCELA CAROLINA",
    "issue_date": "1 SEP 2013",
    "nationality": "CHILENA",
    "number": "12.749.625-K",
    "sex": "F",
    "surname": [
      "FERNANDEZ",
      "GATICA"
    ]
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
