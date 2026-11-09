# RecognizeExitEntryPermit

Exit-Entry Permit for Traveling to and from Hong Kong, Macao, and Taiwan OCR detects and extracts text from images of exit-entry permits and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/exit-entry-permit`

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
    optional    boolean    body    Whether to return the portrait. Value options are as follows:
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

Run `hcloud OCR RecognizeExitEntryPermit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeExitEntryPermit --skeleton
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
hcloud OCR RecognizeExitEntryPermit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name
    string    Name
  result.name_en
    string    Name in English
  result.sex
    string    Gender
  result.birth_date
    string    Date of birth
  result.number
    string    Permit number
  result.issuing_authority
    string    Issuing authority
  result.issue_place
    string    Place where the permit is issued
  result.valid_period
    string    Date of expiry
  result.machine_code
    string    Machine-readable code
  result.portrait_image
    string    Base64 code of the portrait. This parameter is available only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the portrait on the original image
  result.type
    string    Certificate type. Value options are as follows:
    - Exit-Entry Permit for Traveling to and from Hong Kong and Macao
    - Exit-Entry Permit for Traveling to and from Taiwan
  result.side
    string    Whether the front or back side of the permit is displayed. Value options are as follows:
    - front: front side
    - back: back side
  result.endorsement_info_hk.endorsement_type
    string    Endorsement type
  result.endorsement_info_hk.valid_round_trips
    string    Number of valid round journeys on the endorsement
  result.endorsement_info_hk.endorsement_valid_period
    string    Date of expiry of the endorsement
  result.endorsement_info_hk.remark
    string    Endorsement remarks
  result.endorsement_info_hk.issue_info
    string    Endorsement issuing information
  result.endorsement_info_mo.endorsement_type
    string    Endorsement type
  result.endorsement_info_mo.valid_round_trips
    string    Number of valid round journeys on the endorsement
  result.endorsement_info_mo.endorsement_valid_period
    string    Date of expiry of the endorsement
  result.endorsement_info_mo.remark
    string    Endorsement remarks
  result.endorsement_info_mo.issue_info
    string    Endorsement issuing information
  result.endorsement_info_tw.endorsement_type
    string    Endorsement type
  result.endorsement_info_tw.valid_round_trips
    string    Number of valid round journeys on the endorsement
  result.endorsement_info_tw.endorsement_valid_period
    string    Date of expiry of the endorsement
  result.endorsement_info_tw.remark
    string    Endorsement remarks
  result.endorsement_info_tw.issue_info
    string    Endorsement issuing information
  result.confidence.name
    number    Confidence of Name
  result.confidence.name_en
    number    Confidence of English Name
  result.confidence.birth_date
    number    Confidence of Birth Date
  result.confidence.sex
    number    Confidence of Sex
  result.confidence.number
    number    Confidence of number
  result.confidence.valid_period
    number    Confidence of validity period
  result.confidence.issuing_authority
    number    Confidence of issuing authority
  result.confidence.issue_place
    number    Confidence of Issue Place
  result.confidence.machine_code
    number    Machine Code Confidence
  result.confidence.type
    number    Confidence of Type
  result.confidence.side
    number    Confidence of Side
  result.confidence.endorsement_info_hk
    object    Confidence of Hong Kong endorsement information
  result.confidence.endorsement_info_mo
    object    Confidence of Macao endorsement information
  result.confidence.endorsement_info_tw
    object    Confidence of Taiwan endorsement information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth_date": "1970.12.21",
    "confidence": {
      "birth_date": 0.9014,
      "issue_place": 0.9749,
      "issuing_authority": 0.9635,
      "machine_code": 0.8945,
      "name": 0.9254,
      "name_en": 0.9245,
      "number": 0.9741,
      "sex": 0.9896,
      "side": 0.9785,
      "type": 0.965,
      "valid_period": 0.9542
    },
    "issue_place": "Guangdong",
    "issuing_authority": "Bureau of Exit and Entry Administration of the Ministry of Public Security",
    "machine_code": "CSCA3xxxxxxx\u003c290xxxx\u003c810xxxx\u003c2",
    "name": "Zhang San",
    "name_en": "ZHANG, SAN",
    "number": "C319XXXXX",
    "portrait_image": "/9j/4AAQSkZJRg…",
    "portrait_location": [
      [
        1174,
        1326
      ],
      [
        1378,
        1294
      ],
      [
        1416,
        1534
      ],
      [
        1212,
        1566
      ]
    ],
    "sex": "M",
    "side": "front",
    "type": "Exit-Entry Permit for Traveling to and from Hong Kong and Macao",
    "valid_period": "2016.01.04 - 2026.01.03"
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
