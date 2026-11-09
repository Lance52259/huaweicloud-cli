# RecognizeWebImage

Web Image recognizes characters in a web image and returns the structured result in JSON format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/web-image`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-2#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
      After an enterprise project is created, parameter transfer involves the following scenarios:
      - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
      - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
      - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --detect_direction
    optional    boolean    body    Whether to enable the function of aligning tilted images. The options are as follows:
    - true: The tilted image is aligned.
    - false: The tilted image is not aligned.
    > NOTE:
    - An image tilted at any angle can be aligned. If this parameter is not specified, the default value false is used.。
  --detect_font
    optional    boolean    body    The value is of the Boolean type. If this parameter is not transferred, the slice font is not checked by default. If this parameter is set to True, the slice font type is checked and the five most similar font names are returned.
  --detect_text_direction
    optional    boolean    body    The value is of the Boolean type. If this parameter is not transferred, the default value True is used, indicating that the text direction of each field is detected. If this parameter is set to False, the text direction is not detected. If all text in the image faces up, you are advised to set this parameter to False.
  --extract_type.[N]
    optional    array<string>    body    Structured data extraction parameter list. Currently, only the image width and height are supported. The input parameter value of the image width and height is image_size.
    
    If this parameter is not set or is deleted, this parameter will not be used.
  --image
    optional    string    body    Set either this parameter or url. The Base64 encoding of a single image must not exceed 10 MB. As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB. No side of the image can be smaller than 15 or larger than 30,000 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, GIF, or WEBP format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 30,000 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, GIF, or WEBP format can be recognized.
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

Run `hcloud OCR RecognizeWebImage --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeWebImage --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_direction": true,
    "detect_font": true,
    "detect_text_direction": true,
    "extract_type": [
      {}
    ],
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
hcloud OCR RecognizeWebImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.words_block_count
    integer    Number of detected text blocks.
  result.words_block_list.[N].words
    string    Recognition result of a text block.
  result.words_block_list.[N].confidence
    number    Confidence information of a related field. The value ranges from 0 to 1.
    
    A higher confidence level indicates a higher reliability and accuracy of the corresponding field identified.
    
    The confidence is not equal to the accuracy, and is calculated through related algorithms.
  result.words_block_list.[N].location.[N].[N]
    array<integer>    Recognized location information about a text block
  result.words_block_list.[N].font_list.[N]
    array<string>    Font type to which a text block belongs. It is in list format, indicating the font type closest to the text in the text block.
  result.words_block_list.[N].font_scores.[N]
    array<number>    Indicates the probability of the font type to which a text block belongs. It is in the form of a list and corresponds to font_list. It indicates the probability that the text in the text block belongs to a certain font type.
  result.extracted_data.contact_info.name
    string    Name, which is returned when contact_info is transferred.
  result.extracted_data.contact_info.phone
    string    Contact phone number, which is returned when contact_info is transferred.
  result.extracted_data.contact_info.province
    string    Province, which is returned when contact_info is transferred.
  result.extracted_data.contact_info.city
    string    City, which is returned when contact_info is transferred.
  result.extracted_data.contact_info.district
    string    County, which is returned when contact_info is transferred.
  result.extracted_data.contact_info.detail_address
    string    Detailed address (excluding the province, city, or district), which is returned when contact_info is transferred.
  result.extracted_data.image_size.height
    integer    Image width, which is returned when image_size is passed.
  result.extracted_data.image_size.width
    integer    Image height, which is returned when image_size is passed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "extracted_data": {},
    "words_block_count": 2,
    "words_block_list": [
      {
        "confidence": 0.995,
        "location": [
          [
            13,
            476
          ],
          [
            91,
            332
          ],
          [
            125,
            351
          ],
          [
            48,
            494
          ]
        ],
        "words": "Words recognized from the image"
      },
      {
        "confidence": 0.991,
        "location": [
          [
            13,
            476
          ],
          [
            91,
            332
          ],
          [
            125,
            351
          ],
          [
            48,
            494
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
