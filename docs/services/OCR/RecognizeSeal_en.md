# RecognizeSeal

This API detects and extracts seals from images of contract documents or common receipts, as well as erases seals from images, and converts the results of seal detection, recognition, erasure, and extraction into an editable JSON format. For details about the constraints on using this API, see Constraints and Limitations. For details about how to use this API, see Introduction to OCR.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/seal`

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
  --data
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image, or PDF file must not exceed 10 MB.
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    An example is /9j/4AAQSkZJRgABAg.... If the image data contains an unnecessary prefix, the error "The image format is not supported" is reported.
  --pdf_page_number
    optional    integer    body    Specify which page of the PDF to recognize. If this parameter is specified, the content on the specified page is identified. If this parameter is not specified, the default is to recognize the first page.
  --return_erased_seal_image
    optional    boolean    body    Whether to return the Base64-encoded image after the seal has been erased. The options are:
    - true: The Base64-encoded image after the seal has been erased is returned.
    - false: The Base64-encoded image after the seal has been erased is not returned.
    
    If not specified, the system does not return the Base64-encoded image after the seal has been erased by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --return_seal_image
    optional    boolean    body    Whether to return the extracted seal as a Base64-encoded image. The options are:
    - true: The extracted seal is returned as a Base64-encoded image.
    - false: The extracted seal is not returned as a Base64-encoded image.
    
    If not specified, the system does not return the extracted seal as a Base64-encoded image by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --url
    optional    string    body    Set either this parameter or data.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public HTTP/HTTPS URL, for example, https://support.huaweicloud.com/api-ocr/zh-cn_image_0000001079447456.png
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeSeal --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeSeal --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": "string",
    "pdf_page_number": 0,
    "return_erased_seal_image": true,
    "return_seal_image": true,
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
hcloud OCR RecognizeSeal --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.seal_list.[N].type
    string    Seal type. The options are circle (circular seal), ellipse (elliptical seal), rectangle (square seal), triangle (triangular seal), and rhombus (diamond-shaped seal).
  result.seal_list.[N].seal_image
    string    Base64-encoded image of the extracted single seal
  result.seal_list.[N].confidence
    number    Confidence level of the seal's position
  result.seal_list.[N].location.[N].[N]
    array<integer>    List of the seal's position information
  result.seal_list.[N].words_block_list.[N].words
    string    Seal text block
  result.seal_list.[N].words_block_list.[N].words_confidence
    number    Confidence level of the seal's text block
  result.erased_seal_image
    string    Base64-encoded image after the seal has been erased from the input image.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "erased_seal_image": "/9j/4AAQSkZJRgABAQAAAQABAA36K...",
    "seal_list": [
      {
        "confidence": 0.9834,
        "location": [
          [
            262,
            321
          ],
          [
            447,
            321
          ],
          [
            447,
            507
          ],
          [
            262,
            507
          ]
        ],
        "seal_image": "/9j/4AAQSkZJRgABAQAAAQABAAD...",
        "type": "circle",
        "words_block_list": [
          {
            "words": "1100000256848",
            "words_confidence": 0.9269
          },
          {
            "words": "Words recognized from the seal image",
            "words_confidence": 0.9999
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
