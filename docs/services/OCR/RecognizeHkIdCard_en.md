# RecognizeHkIdCard

Hong Kong ID Card OCR detects and extracts text from images of Hong Kong-issued ID cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/hk-id-card`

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
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --return_portrait_image
    optional    boolean    body    Whether to return the location of the portrait on the ID card. Value options are as follows:
    - true: The Base64 code of the portrait on the ID card will be returned.
    - false: The Base64 code of the portrait on the ID card will not be returned.
    If this parameter is not specified, false is used by default. In this case, the Base64 code of the portrait on the ID card will not be returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the portrait on the ID card. Value options are as follows:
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

Run `hcloud OCR RecognizeHkIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeHkIdCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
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
hcloud OCR RecognizeHkIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name
    string    Name in Chinese
  result.name_en
    string    Name in English
  result.sex
    string    Gender. Value options are as follows:
    M:male
    F:female
  result.birth_date
    string    Date of birth
  result.number
    string    ID card number
  result.symbols
    string    Symbol on the ID card
  result.name_telegraph_code
    string    Name in Chinese telegraph code
  result.permanent
    boolean    Whether the ID card is a Hong Kong permanent ID card. Value options are as follows:
    true: permanent
    false: non-permanent
  result.initial_issue_date
    string    Date of first issue
  result.issue_date
    string    Date of issue
  result.portrait_location.[N].[N]
    array<integer>    Location of the portrait on the original image
  result.portrait_image
    string    Base64-encoded profile image. The profile with a larger size is returned by default.
    This parameter is available only when return_portrait_image is set to true.
  result.confidence
    object    Confidence of each field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth_date": "01-01-1988",
    "confidence": {
      "birth_date": 0.9993,
      "initial_issue_date": 0.963,
      "issue_date": 0.9998,
      "name": 0.8876,
      "name_en": 0.9988,
      "name_telegraph_code": 0.9998,
      "number": 0.9832,
      "permanent": 0.9223,
      "sex": 0.9997,
      "symbols": 0.959
    },
    "initial_issue_date": "(01-99)",
    "issue_date": "15-09-18",
    "name": "Name recognized from the image",
    "name_en": "ZHANG, SAN",
    "name_telegraph_code": "39xxxxxxx174",
    "number": "C66xxxx(E)",
    "permanent": true,
    "portrait_location": [
      [
        35,
        115
      ],
      [
        154,
        115
      ],
      [
        153,
        263
      ],
      [
        34,
        263
      ]
    ],
    "sex": "F",
    "symbols": "***AZ"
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
