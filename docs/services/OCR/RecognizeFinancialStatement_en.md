# RecognizeFinancialStatement

This API detects and extracts text from images of financial statements and converts the text into a structured format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/financial-statement`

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
  --return_confidence
    optional    boolean    body    Whether to return the field recognition confidence, which is accurate to four decimal places. The options are:
    - true: The field confidence is returned.
    - false: The field confidence is not returned.
    
    > Note:
    - If not transferred, the default value false is used, indicating that the field confidence is not returned.
  --return_excel
    optional    boolean    body    Whether to return the Base64-encoded field for converting a table into a Microsoft Excel file. The options are:
    - true: The Base64-encoded excel field will be returned.
    - false: The field confidence is not returned.
    
    > Note:
    - You can use the Python function base64.b64decode to decode the returned Excel code and save it as an .xlsx file.
  --return_image_size
    optional    boolean    body    Size of the calibrated image. The options are:
    - true: The size of the calibrated image will be returned.
    - false: The size of the calibrated image will not be returned.
    
    > Note:
    - If not specified, false is used by default.
  --return_rectification_matrix
    optional    boolean    body    Perspective transformation matrix. The options are:
    - true: The perspective transformation matrix will be returned.
    - false: The perspective transformation matrix will not be returned.
    
    > Note:
    - If not specified, false is used by default. In this case, the perspective transformation matrix will not be returned.
  --return_table_location
    optional    boolean    body    Coordinates of the statement. The options are:
    - true: The coordinates will be returned.
    - false: The coordinates will not be returned.
    
    > Note:
    - If not specified, false is used by default.
  --return_text_location
    optional    boolean    body    Whether to return coordinates of text blocks and cells. The options are:
    - true: Coordinates of text blocks and cells will be returned.
    - false: Coordinates of text blocks and cells will not be returned.
    
    > Note:
    - If not specified, false is used by default.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeFinancialStatement --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeFinancialStatement --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_confidence": true,
    "return_excel": true,
    "return_image_size": true,
    "return_rectification_matrix": true,
    "return_table_location": true,
    "return_text_location": true,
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
hcloud OCR RecognizeFinancialStatement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.words_region_count
    integer    Number of the recognized tables and text areas
  result.words_region_list.[N].type
    string    Area attribute: text or table
  result.words_region_list.[N].words_block_count
    number    Number of detected text blocks Each block in the text area is a text field while each block in the table area is a cell.
  result.words_region_list.[N].table_location.[N].[N]
    array<integer>    Cell location information
  result.words_region_list.[N].words_block_list.[N].words
    string    Text block content. When the input parameter return_text_location is set to false, a text value is returned for each cell. Texts in different lines are combined using the newline characters.
  result.words_region_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    Text block location information
  result.words_region_list.[N].words_block_list.[N].confidence
    number    Confidence of related fields. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not the measured accuracy.
  result.words_region_list.[N].words_block_list.[N].rows.[N]
    array<integer>    Row information of a cell, in list format. Multiple consecutive values indicate that a cell is broken into multiple rows.
  result.words_region_list.[N].words_block_list.[N].columns.[N]
    array<integer>    Cell column information, in table format. Multiple consecutive values indicate that a cell is broken into multiple columns.
  result.words_region_list.[N].words_block_list.[N].cell_location.[N].[N]
    array<integer>    Cell position information
  result.excel
    string    The table image is converted into the Base64 encoded string of the Excel file. The text and table in the image are written into the Excel file by position and can be edited. You can use base64.b64decode to decode the returned Excel code and save it as an .xlsx file.
  result.image_size.height
    integer    Height of the corrected image
  result.image_size.width
    integer    Width of the corrected image
  result.rectification_matrix.[N].[N]
    array<number>    Perspective transformation matrix returned
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "excel": "AQSkZJRgABAgEASABIAAD/4RFZRXhpZgAATU0AKg…",
    "image_size": {
      "height": 2501,
      "width": 1701
    },
    "words_region_count": 2,
    "words_region_list": [
      {
        "type": "text",
        "words_block_count": 1,
        "words_block_list": [
          {
            "confidence": 0.999,
            "words": "Text block 1 recognized in the text area"
          }
        ]
      },
      {
        "table_location": [
          [
            120,
            106
          ],
          [
            200,
            106
          ],
          [
            200,
            351
          ],
          [
            120,
            351
          ]
        ],
        "type": "table",
        "words_block_count": 2,
        "words_block_list": [
          {
            "columns": [
              0
            ],
            "confidence": 0.9963,
            "rows": [
              0
            ],
            "words": "Liabilities and owners' equities (or shareholders' equities)"
          },
          {
            "columns": [
              1
            ],
            "confidence": 0.9999,
            "rows": [
              0
            ],
            "words": "Line No."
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
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
