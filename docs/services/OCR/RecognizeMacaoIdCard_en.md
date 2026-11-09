# RecognizeMacaoIdCard

Macao Resident ID Card detects and extracts text from images of Macao-issued ID cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/macao-id-card`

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
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait. Value options are as follows:
    - true: The Base64 code of the portrait on the ID card will be returned.
    - false: The Base64 code of the portrait on the ID card will not be returned.
    If this parameter is not specified, false is used by default. In this case, the Base64 code of the portrait on the ID card will not be returned.
  --side
    optional    string    body    front: front of an ID card
    back: back of an ID card
    If this parameter is left empty or not included, the system automatically recognizes whether the image is the front or back of an ID card. To ensure accuracy, set this parameter.
  --url
    optional    string    body    Set either this parameter or image.
    The Base64-encoded image must not exceed 10 MB in size.
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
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

Run `hcloud OCR RecognizeMacaoIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeMacaoIdCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_portrait_image": true,
    "side": "string",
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
hcloud OCR RecognizeMacaoIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.side
    string    Whether the front or back side of the ID card is displayed. Value options are as follows:
    - front: front side
    - back: back side
  result.name
    string    Name
  result.name_en
    string    Name in English. Words in the name are separated by spaces.
  result.sex
    string    Gender. Value options are M and F. M indicates male and F indicates female.
  result.issue_date
    string    Date of issue
  result.expiry_date
    string    Date of expiry
  result.birth_date
    string    Date of birth
  result.initial_issue_date
    string    Date of first issue
  result.height
    string    Height
  result.number
    string    ID card number
  result.symbols
    string    Code for place of birth and gender
  result.machine_code1
    string    Machine-readable code in the first line on the back of an ID card
  result.machine_code2
    string    Machine-readable code in the second line on the back of an ID card
  result.machine_code3
    string    Machine-readable code in the third line on the back of an ID card
  result.portrait_image
    string    Base64 code of the head portrait on the ID card.
    If input parameter return_portrait_image is missing, this parameter does not exist.
  result.confidence
    object    Confidence of related fields. A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth_date": "08-08-1980",
    "confidence": {
      "birth_date": 0.9234,
      "expiry_date": 0.9234,
      "height": 0.9234,
      "initial_issue_date": 0.9234,
      "issue_date": 0.9234,
      "name": 0.9234,
      "name_en": 0.9234,
      "number": 0.9234,
      "sex": 0.9234,
      "symbols": 0.9234
    },
    "expiry_date": "08-08-2022",
    "height": "166",
    "initial_issue_date": "18-02-2000",
    "issue_date": "08-08-2012",
    "name": "Name recognized from the image",
    "name_en": "ZHANG, SAN",
    "number": "784-1995-xxxxxxx-4",
    "sex": "M",
    "symbols": "AS"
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
