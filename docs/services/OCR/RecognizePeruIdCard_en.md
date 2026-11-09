# RecognizePeruIdCard

This API detects and extracts text from Peru-issued identity cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/peru-id-card`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, TIFF, or PDF format can be recognized. PDFs with multiple pages can also be recognized.
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait. The options are as follows:
    
    - true: The Base64 code of the portrait on the ID card will be returned.
    - false: The returned value is null.
    If this parameter is not specified, false is used by default. In this case, a null value is returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the portrait on the ID card. The options are as follows:
    
    - true: The location of the portrait on the ID card will be returned.
    - false: The returned value is null.
    If this parameter is not specified, false is used by default. In this case, a null value is returned.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, TIFF, or PDF format can be recognized. PDFs with multiple pages can also be recognized.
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

Run `hcloud OCR RecognizePeruIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizePeruIdCard --skeleton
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
hcloud OCR RecognizePeruIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.cui_number
    string    ID number
  result.first_surname
    string    First surname
  result.second_surname
    string    Second surname
  result.given_name
    string    Given name
  result.sex
    string    Gender
  result.marital_status
    string    Marital status
  result.birth_date
    string    Date of birth
  result.nationality
    string    Nationality
  result.issue_date
    string    Issuance date
  result.expiry_date
    string    Expiration date
  result.birth_place
    string    Birthplace code
  result.voting_group
    string    Voting group
  result.organ_donation
    string    Organ donation willingness
  result.registration_date
    string    Registration date
  result.portrait_image
    string    Base64 code of the portrait This parameter is returned only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the portrait on the original image
  result.address
    string    Address
  result.department
    string    Department
  result.province
    string    Province
  result.district
    string    District
  result.remarks
    string    Remarks
  result.machine_code1
    string    Machine code in the first line
  result.machine_code2
    string    Machine code in the second line
  result.machine_code3
    string    Machine code in the third line
  result.duplicate
    boolean    Whether the ID card is a duplicate. The options are as follows:
    -  true: The ID card is a duplicate.
    -  false: The ID card is not a duplicate.
  result.confidence.{*}
    number    Confidence of each field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "xxx",
    "birth_date": "xx 01 1991",
    "birth_place": "240102",
    "confidence": {
      "address": 0.9021,
      "birth_date": 0.8828,
      "birth_place": 0.9122,
      "cui_number": 0.9282,
      "department": 0.8973,
      "district": 0.8647,
      "duplicate": 0.8703,
      "expiry_date": 0.9158,
      "first_surname": 0.9016,
      "given_name": 0.9307,
      "issue_date": 0.9226,
      "machine_code1": 0.8384,
      "machine_code2": 0.9363,
      "machine_code3": 0.9046,
      "marital_status": 0.6044,
      "nationality": 0.8826,
      "organ_donation": 0.8826,
      "portrait_image": 0.945,
      "portrait_location": 0.994,
      "province": 0.8769,
      "registration_date": 0.913,
      "remarks": 0.8476,
      "second_surname": 0.9309,
      "sex": 0.8633,
      "voting_group": 0.8826
    },
    "cui_number": "4687xxx3-4",
    "department": "xxx",
    "district": "xxx",
    "duplicate": false,
    "expiry_date": "13 11 2025",
    "first_surname": "LANDEO",
    "given_name": "YONATHAN DAVID",
    "issue_date": "31 12 2021",
    "machine_code1": "I\u003cPER46873763\u003c0\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "machine_code2": "9101276M2511133PER\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c0",
    "machine_code3": "LANDEO\u003c\u003cYONATHAN\u003cDAVID\u003c\u003c\u003c\u003c\u003c\u003c\u003c\u003c",
    "marital_status": "C",
    "nationality": "xx",
    "organ_donation": "xx",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDA...",
    "portrait_location": [
      [
        25,
        55
      ],
      [
        138,
        55
      ],
      [
        139,
        216
      ],
      [
        26,
        217
      ]
    ],
    "province": "xxx",
    "registration_date": "26 03 2009",
    "remarks": "xxx",
    "second_surname": "CARHUALLANQUI",
    "sex": "M",
    "voting_group": "xx"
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
