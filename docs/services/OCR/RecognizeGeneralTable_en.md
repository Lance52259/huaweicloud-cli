# RecognizeGeneralTable

Detects and extracts the text in general table images that you upload (or the URLs redirecting to the image files stored on OBS), and converts the text into structured format. For details about the constraints on using this API, see [Constraints](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/general-table`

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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_char_location
    optional    boolean    body    Coordinate information of the returned single character. The values are as follows:
    - true: The coordinates of a single character will be returned.
    - false: The coordinates of a single character will not be returned.
    
    If this parameter is not specified, false is used by default. In this case, the coordinates will not be returned. If this parameter is set to true, return_text_location must be true.
  --return_confidence
    optional    boolean    body    Whether to return the confidence score. Possible values are as follows:
    - true: The confidence will be returned.
    - false: The confidence will not be returned.
    
    > Note:
    - If this parameter is not specified, the default value false is used.
  --return_excel
    optional    boolean    body    Whether to return the Base64-encoded field for converting a table into a Microsoft Excel file. The options are as follows:
    - true: The excel field is returned, indicating the Base64 code of the recognition result in an XLSX table.
    - false: The coordinates of a single character will not be returned. The default value is false.
    
    > Note:
    - You can use the Python function base64.b64decode to decode the returned Excel code and save it as an .xlsx file.
  --return_rectification_matrix
    optional    boolean    body    The options are as follows:
    - true: The perspective transformation matrix will be returned.
    - false: The coordinates of a single character will not be returned.
    
    If this parameter is not specified, false is used by default. In this case, the perspective transformation matrix will not be returned.
  --return_text_location
    optional    boolean    body    Whether to return coordinates of text blocks and cells. Possible values are as follows:
    - true: Return coordinates of text blocks and cells.
    - false: The coordinates of a single character will not be returned.
    
    > Note:
    - If this parameter is not specified, the default value false is used.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
  --with_borders
    optional    boolean    body    The options are as follows:
    - true: The input image contains only bordered tables, and only bordered tables are recognized.
    - false: The input image may contain borderless tables, and both bordered and borderless tables are recognized.
    
    When this parameter is not specified, the default value is false, which indicates that both bordered and borderless tables are recognized. If it is confirmed that the input image only contains bordered tables, setting this parameter to true can achieve better recognition results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeGeneralTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeGeneralTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_char_location": true,
    "return_confidence": true,
    "return_excel": true,
    "return_rectification_matrix": true,
    "return_text_location": true,
    "url": "string",
    "with_borders": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeGeneralTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.words_region_count
    integer    Number of text areas.
  result.words_region_list.[N].type
    string    Type of the text identification area. Possible values are as follows:
    - text: text recognition area.
    - table: table recognition area.
  result.words_region_list.[N].words_block_count
    integer    Number of text blocks recognized in a sub-area.
  result.words_region_list.[N].words_block_list.[N].words
    string    Recognition result of a text block.
  result.words_region_list.[N].words_block_list.[N].confidence
    number    Average confidence of fields. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
  result.words_region_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    Location of a text block.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].words
    string    Recognition result of a text block.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].confidence
    number    Average confidence of fields. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].location.[N].[N]
    array<integer>    Location of a text block.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char
    string    Recognition result of a single character.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char_confidence
    number    Confidence of a single character. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
  result.words_region_list.[N].words_block_list.[N].words_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    Location of a text block.
  result.words_region_list.[N].words_block_list.[N].rows.[N]
    array<integer>    Rows occupied by text blocks.
  result.words_region_list.[N].words_block_list.[N].columns.[N]
    array<integer>    Columns occupied by text blocks.
  result.words_region_list.[N].words_block_list.[N].cell_location.[N].[N]
    array<integer>    Cell location information.
  result.excel
    string    The table image is converted into the Base64 code of the Excel file. The text and table in the image are written into the Excel file by position. Decode the returned code using base64.b64decode and save it as an .xlsx file.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "words_region_count": 2,
    "words_region_list": [
      {
        "type": "text",
        "words_block_count": 1,
        "words_block_list": [
          {
            "confidence": 0.9991,
            "words": "Text area recognition text block 1"
          }
        ]
      },
      {
        "type": "table",
        "words_block_count": 2,
        "words_block_list": [
          {
            "columns": [
              0
            ],
            "confidence": 0.9942,
            "rows": [
              0
            ],
            "words": "Table area recognition text block 1"
          },
          {
            "columns": [
              1,
              2
            ],
            "confidence": 0.914,
            "rows": [
              0
            ],
            "words": "Table area recognition text block 2"
          }
        ]
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "result": {
    "error_code": "AIS.0103",
    "error_msg": "The image size does not meet the requirements."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
