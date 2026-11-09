# RecognizeHealthCode

Supports structured identification of 14 key fields in different formats of epidemic prevention health codes, nucleic acid detection records, and trip cards in different regions of the country. Identifies four health code colors, including green, yellow, red, and gray. The confidence of each key field can be returned to improve the manual verification efficiency. For details about the constraints on using this API, see [Constraints](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/health-code`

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
  --detect_direction
    optional    boolean    body    Indicates whether to correct the tilt angle of an image. The options are as follows:
    - true: Correcting the tilt angle of a picture
    - false: Do not correct the tilt angle of the picture
    
    Calibration at any angle is supported. If this parameter is not specified, the default value false is used.
  --image
    optional    string    body    Set either this parameter or url. The Base64 encoding of a single image must not exceed 10 MB. As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB. No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. 
    Image URL. Currently, the following URLs are supported:
    - Public HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeHealthCode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeHealthCode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_direction": true,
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
hcloud OCR RecognizeHealthCode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    Type of epidemic prevention code:
    - Health code: health_code
    - Nucleic acid test record: pcr_test_record
    - Communication travel card: travel_card
    - Other: other
  result.name
    string    Name
  result.idcard_number
    string    ID Card No.
  result.phone_number
    string    Phone number.
  result.province
    string    Province
  result.city
    string    City
  result.time
    string    Update time of health code or itinerary card
  result.color
    string    Health code or itinerary card color.
    The options of the health code color are as follows:
    
    - "green", Code green.
    - "yellow", Code yellow.
    - "red", Code red.
    - "gray", Code gray.
    
    Trip card color options include:
    
    - "green", Code green.
    - "yellow", Code yellow.
    - "red", Code red.
  result.vaccination_status
    string    Vaccination status. The options are as follows:
    
    - Not vaccinated
    - Vaccination in progress
    - No vaccination records
    - 1 dose administered
    - 2 doses administered
    - 3 doses administered
    - Completed Coronavirus Vaccination
  result.test_interval
    string    Nucleic acid detection interval. The options are as follows:
    - In 24 hours.
    - In 48 hours.
    - In 72 hours.
    - In 5 days.
    - Within 7 days
    - Seven days out.
  result.pcr_test_result
    string    Nucleic acid test result. The options are as follows:
    - "positive," as in masculine.
    - "negative," as in feminine.
    - "unknown."
  result.pcr_test_organization
    string    PCR test organization
  result.pcr_test_time
    string    PCR test result update time
  result.pcr_sampling_time
    string    PCR test sampling time
  result.reached_city.[N]
    array<string>    Route address of trip card
  result.confidence
    object    Confidence information of a related field.
  result.words_block_count
    integer    Number of detected text blocks.
  result.words_block_list.[N].words
    string    Recognition result of a text block.
  result.words_block_list.[N].location.[N].[N]
    array<integer>    Location of a text block.
  result.words_block_list.[N].confidence
    number    Confidence of recognition results of the text block.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "city": "City recognized from the image",
    "color": "green",
    "confidence": {
      "city": 0.8785,
      "color": 0.615,
      "idcard_number": 0,
      "name": 0.9003,
      "pcr_sampling_time": 0,
      "pcr_test_organization": 0,
      "pcr_test_result": 0,
      "pcr_test_time": 0,
      "phone_number": 0,
      "province": 0,
      "reached_city": 0,
      "time": 0.9174,
      "type": 0.615,
      "vaccination_status": 0.8691
    },
    "idcard_number": "",
    "name": "Name recognized from the image",
    "pcr_sampling_time": "",
    "pcr_test_organization": "",
    "pcr_test_result": "",
    "pcr_test_time": "",
    "phone_number": "",
    "province": "Province recognized from the image",
    "reached_city": [],
    "time": "2022-03-30 15:37:13",
    "type": "health_code",
    "vaccination_status": "Vaccination Status recognized from the image",
    "words_block_count": 16,
    "words_block_list": [
      {
        "confidence": 0.8327,
        "location": [
          [
            754,
            21
          ],
          [
            855,
            21
          ],
          [
            855,
            60
          ],
          [
            754,
            60
          ]
        ],
        "words": "Words recognized from the image"
      },
      {
        "confidence": 0.7972,
        "location": [
          [
            929,
            22
          ],
          [
            1022,
            22
          ],
          [
            1022,
            59
          ],
          [
            929,
            59
          ]
        ],
        "words": "Words recognized from the image"
      }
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
