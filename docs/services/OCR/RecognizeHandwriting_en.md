# RecognizeHandwriting

This API detects and extracts handwritten and printed text from document images and convert the text into a structured JSON format. For details about the constraints on using this API, see Constraints and Limitations. For details about how to use this API, see Introduction to OCR.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/handwriting`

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
  --char_set
    optional    string    body    Character set. You can specify the range of the output character set as required. The options are:
    
    - "digit": digital mode
    
    - "letter": uppercase and lowercase letters
    
    - "digit_letter": digit + letter mode
    
    - "general": digit + letter + Chinese character mode
    
    > Note: 
    - If not set, general is used by default.
  --detect_direction
    optional    boolean    body    Whether to align the tilted image. The options are:
    - true: The tilted image will be aligned.
    - false: The tilted image will not be aligned.
    
    > Note: 
    - An image tilted to any angle can be aligned. If this parameter is not specified, false is used by default.
    - If the image to be recognized is tilted, you are advised to set this parameter to true.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --quick_mode
    optional    boolean    body    Whether to enable the quick mode. For a single-line text image (the image contains only one line of text and the text area occupies more than 50% of the image), the recognition results can be returned more quickly when this quick mode is enabled. The options are:
    - true: The quick mode will be enabled.
    - false: The quick mode will be disabled.
    
    > Note: 
    - If not set, false is used by default. In this case, the quick mode will be disabled.
  --url
    optional    string    body    Set either this parameter or image.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Images only in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeHandwriting --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeHandwriting --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "char_set": "string",
    "detect_direction": true,
    "image": "string",
    "quick_mode": true,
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
hcloud OCR RecognizeHandwriting --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.words_block_count
    integer    Number of detected text blocks.
    "segment_digit" and "segment" default to 1.
  result.words_block_list.[N].words
    string    Text block recognition results
  result.words_block_list.[N].type
    string    Type of the recognition result. The return value is text.
  result.words_block_list.[N].confidence
    number    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
  result.words_block_list.[N].location.[N].[N]
    array<integer>    Location information about a words block
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "words_block_count": 2,
    "words_block_list": [
      {
        "confidence": 0.98,
        "location": [
          [
            282,
            45
          ],
          [
            461,
            47
          ],
          [
            460,
            77
          ],
          [
            280,
            76
          ]
        ],
        "type": "handwriting",
        "words": "Words recognized from the image"
      },
      {
        "confidence": 0.99,
        "location": [
          [
            949,
            52
          ],
          [
            1095,
            53
          ],
          [
            1100,
            87
          ],
          [
            953,
            86
          ]
        ],
        "type": "handwriting",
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
