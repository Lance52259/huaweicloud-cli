# RecognizeGeneralText

Detects and extracts text from images and returns the recognized text and coordinates. It can be used in various scenarios, such as scanned files, electronic documents, books, receipts, and forms. For details about the constraints on using this API, see [Constraints](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/general-text`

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
  --character_mode
    optional    boolean    body    Whether to enable the single-character mode. The options are as follows:
    - true: The single-character mode is enabled.
    - false: The single-character mode is disabled.
    
    If this parameter is not specified, false is used by default. In this case, information about a single character that occupies a text line will not be returned.
  --detect_direction
    optional    boolean    body    Whether to detect the image direction. Possible values are as follows:
    - true: Enable the image direction detection feature.
    - false: Disable the image direction detection feature.
    
    > Note:
    - Image direction detection from any angle is supported. If this parameter is not specified, the default value false is used, indicating that the image direction is not checked.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image, or PDF file must not exceed 10 MB.
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 30,000 pixels. The image resolution must not exceed 160 million pixels.
    Images only in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --language
    optional    string    body    Language. For details about the options, see the Chinese and English columns in Table 1. If this parameter is not specified, the Chinese and English recognition modes will be used by default.
    **Table 1* Language selection
    | English | Chinese |
    | :--: | :----------: |
    | auto | Automatic language classification |
    | ms | Malay |
    | uk | Ukrainian |
    | hi | Hindi |
    | ru | Russian |
    | vi | Vietnamese |
    | id | Indonesian |
    | th | Thai |
    | zh | Chinese and English |
    | ar | Arabic |
    | de | German |
    | la | Latin |
    | fr | French |
    | it | Italian |
    | es | Spanish |
    | pt | Portuguese |
    | ro | Romanian |
    | pl | Polish |
    | am | Amharic |
    | ja | Japanese |
    | ko | Korean |
    | tr | Turkish  |
    | no | Norwegian |
    | da | Danish |
    | sv | Swedish |
    | km | cambodian |
    | he | Hebrew |
  --pdf_page_number
    optional    integer    body    Specify which page of the PDF to recognize. If this parameter is specified, the content on the specified page is identified. If not specified, the default is to recognize the first page.
  --quick_mode
    optional    boolean    body    Whether to enable the quick mode. If this mode is enabled, a single-line text image (containing only one line of text and the text area occupies more than 50% of the total text area) can be quickly recognized. The options are as follows:
    - true: Enable the quick mode.
    - false: Disable the quick mode.
    
    > Note:
    - If this parameter is not specified, the default value false is used, indicating that the quick mode is disabled.
  --return_markdown_result
    optional    boolean    body    Whether to return the concatenated result of text blocks. The options are:
    - true: Enable the function of returning the concatenated result of text blocks.
    - false: Disable the function of returning the concatenated result of text blocks.
    If this parameter is not passed, the default value false is used.
  --single_orientation_mode
    optional    boolean    body    Whether to enable the single direction mode. The options are as follows:
    - true: Enable the single direction mode.
    - false: Disable the single direction mode.
    
    Enabling this function when text in the image is oriented uniformly improves recognition accuracy. Disabling it when text in the image varies in direction allows for multi-direction text recognition. If this parameter is not specified, false is used by default. In this case, the fields in the image are recognized as in multiple directions by default.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 30,000 pixels. The image resolution must not exceed 160 million pixels.
    Images only in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeGeneralText --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeGeneralText --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "character_mode": true,
    "detect_direction": true,
    "image": "string",
    "language": "string",
    "pdf_page_number": 0,
    "quick_mode": true,
    "return_markdown_result": true,
    "single_orientation_mode": true,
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
hcloud OCR RecognizeGeneralText --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.direction
    number    Image direction. This parameter is valid only when detect_direction is set to true. The anti-clockwise rotation angle of an image is returned. The value ranges from 0 to 359, with a maximum of four decimal places.
    When detect_direction is false, the value of this parameter is -1.
  result.words_block_count
    integer    Number of text blocks to be recognized.
  result.words_block_list.[N].words
    string    Recognition result of a text block.
  result.words_block_list.[N].location.[N].[N]
    array<integer>    Location of a text block.
  result.words_block_list.[N].confidence
    number    Confidence of recognition results of the text block.
  result.words_block_list.[N].char_list.[N].char
    string    Recognition result of a single character.
  result.words_block_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    Location of a single character.
  result.words_block_list.[N].char_list.[N].char_confidence
    number    Confidence of recognition results of a single character.
  result.markdown_result
    string    Recognition result of all concatenated text blocks. Text blocks in the same line are combined using, and text blocks in different lines are combined using.
    This parameter is returned when return_markdown_result is set to true. Otherwise, this parameter is not returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "direction": 67.6506,
    "words_block_count": 1,
    "words_block_list": [
      {
        "char_list": [
          {
            "char": "Words recognized from the image",
            "char_confidence": 0.9999,
            "char_location": [
              [
                517,
                447
              ],
              [
                530,
                479
              ],
              [
                495,
                493
              ],
              [
                482,
                461
              ]
            ]
          },
          {
            "char": "Words recognized from the image",
            "char_confidence": 0.9999,
            "char_location": [
              [
                530,
                479
              ],
              [
                540,
                504
              ],
              [
                505,
                518
              ],
              [
                495,
                493
              ]
            ]
          }
        ],
        "confidence": 0.9999,
        "location": [
          [
            517,
            447
          ],
          [
            540,
            504
          ],
          [
            505,
            518
          ],
          [
            482,
            461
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
