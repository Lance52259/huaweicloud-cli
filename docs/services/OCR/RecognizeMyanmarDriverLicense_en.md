# RecognizeMyanmarDriverLicense

Myanmar Driving License recognizes characters on a Myanmar-issued driver's license and returns the structured result in JSON format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/myanmar-driver-license`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --convert_unicode
    optional    boolean    body    - true: The output is in the unicode format.
    
    - false: The output is in the zawgyi format.
    
    If this parameter is left blank or does not exist, the output format is zawgyi by default.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network: HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the images to be detected reside is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeMyanmarDriverLicense --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeMyanmarDriverLicense --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "convert_unicode": true,
    "image": "string",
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
hcloud OCR RecognizeMyanmarDriverLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.card_number
    string    Number of the Myanmar driving license
  result.card_number_en
    string    Number of the English driving license
  result.name
    string    Name, in Burmese
  result.name_en
    string    Name, in English
  result.nrc_id
    string    National registration card number, in Burmese
  result.nrc_id_en
    string    National registration card number, in English
  result.birth
    string    Date of birth, in Burmese
  result.birth_en
    string    Date of birth, in English
  result.blood_group
    string    Blood type, in Burmese
  result.blood_group_en
    string    Blood type, in English
  result.expiried_date
    string    Date of expiry, in Burmese
  result.expiried_date_en
    string    Date of expiry, in English
  result.confidence.card_number
    number    Number of the Myanmar driving license confidence
  result.confidence.card_number_en
    number    Number of the English driving license confidence
  result.confidence.name
    number    Name, in Burmese confidence
  result.confidence.name_en
    number    Name, in English confidence
  result.confidence.nrc_id
    number    National registration card number, in Burmese confidence
  result.confidence.nrc_id_en
    number    National registration card number, in English confidence
  result.confidence.birth
    number    Date of birth, in Burmese confidence
  result.confidence.birth_en
    number    Date of birth, in English confidence
  result.confidence.blood_group
    number    Blood type, in Burmese confidence
  result.confidence.blood_group_en
    number    Blood type, in English confidence
  result.confidence.expiried_date
    number    Date of expiry, in Burmese confidence
  result.confidence.expiried_date_en
    number    Date of expiry, in English confidence
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth": "၅-၅-၁၉၉၂",
    "birth_en": "5-5-1992",
    "blood_group": "ဘီ",
    "blood_group_en": 2,
    "card_number": "XXXX",
    "card_number_en": "XXXX",
    "confidence": {
      "birth": 0.9998,
      "birth_en": 0.8973,
      "blood_group": 0.6772,
      "blood_group_en": 0.6721,
      "card_number": 0.8252,
      "card_number_en": 0.8971,
      "expiried_date": 0.9994,
      "expiried_date_en": 0.758,
      "name": 0.985,
      "name_en": 0.9528,
      "nrc_id": 0.9972,
      "nrc_id_en": 0.9993
    },
    "expiried_date": "၁၃-၁-၂၀၂၀",
    "expiried_date_en": "13-1-2020",
    "name": "XXXX",
    "name_en": "XXXX",
    "nrc_id": "XXX",
    "nrc_id_en": "XXX"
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
