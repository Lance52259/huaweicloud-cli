# RecognizePcrTestRecord

Recognizes text information in nucleic acid detection records and returns structured recognition results to users. PCR, full name Polymerase chain reaction, that is, polymerase chain reaction. PCR-test is also known to the public as the nucleic acid detection test for the novel coronavirus.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/pcr-test-record`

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
    - Public network: HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the images to be detected reside is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizePcrTestRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizePcrTestRecord --skeleton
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
hcloud OCR RecognizePcrTestRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name
    string    Name
  result.sampling_time
    string    PCR test sampling time
  result.test_time
    string    PCR test result update time
  result.test_result
    string    PCR test result. The options are as follows:
    - "positive," as in masculine.
    - "negative," as in feminine.
    - "unknown."
  result.confidence.name
    number    Confidence of name
  result.confidence.sampling_time
    number    Confidence of PCR test sampling time
  result.confidence.test_time
    number    Confidence of PCR test result update time
  result.confidence.test_result
    number    Confidence of PCR test result
  result.words_block_count
    integer    Number of detected text blocks.
  result.words_block_list.[N].words
    string    Recognition result of a text block.
  result.words_block_list.[N].location.[N].[N]
    array<integer>    Location of a text block.
  result.words_block_list.[N].confidence
    number    Confidence information of a related field. The value ranges from 0 to 1.
    A higher confidence level indicates a higher reliability and accuracy of the corresponding field identified.
    The confidence is not equal to the accuracy, and is calculated through related algorithms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "confidence": {
      "name": "0.9852",
      "sampling_time": "0.5352",
      "test_result": "0.8745",
      "test_time": "0.6874"
    },
    "name": "Name recognized from the image",
    "sampling_time": "2022-04-24 11:51",
    "test_result": "negative",
    "test_time": "2022-04-24 17:51",
    "words_block_count": 26,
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
