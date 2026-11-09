# RecognizeBankReceipt

Supports character recognition and key-value pair extraction for bank receipt formats to implement efficient, automatic, and structured return.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/bank-receipt`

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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, TIFF, or PDF format can be recognized.
    PDFs are converted to images with a resolution of 200 dpi for document analysis, and they must meet the image size requirements mentioned above. If a PDF has multiple pages, only the first page will be recognized.
  --erase_seal
    optional    boolean    body    Whether to remove the seal that obscures text. The options are as follows:
    - true: Enables the seal erasure function.
    - false: Disables the seal erasure function.
    Setting it to true can improve the accuracy of text recognition in the areas covered by the seal.
  --page_num
    optional    integer    body    Specify which page of the PDF to recognize. If this parameter is specified, the content on the specified page is identified. If this parameter is not specified, the default is to recognize the first page. This parameter is valid only when the file is in PDF format.
  --single_orientation_mode
    optional    boolean    body    Whether to enable the single direction mode. The options are as follows:
    - true: Enable the single direction mode.
    - false: Disable the single direction mode.
    Enabling this function when text in the image is oriented uniformly improves recognition accuracy. Disabling it when text in the image varies in direction allows for multi-direction text recognition. If not specified, true is used by default. In this case, the fields in the image are recognized as in a single direction by default.
  --url
    optional    string    body    Set either this parameter or data.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, TIFF, or PDF format can be recognized.
    URL of the image or PDF file. Currently, the following URLs are supported:
    - Public HTTP/HTTPS URL, for example, https://support.huaweicloud.com/api-ocr/zh-cn_image_0000001079447456.png
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeBankReceipt --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeBankReceipt --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data": "string",
    "erase_seal": true,
    "page_num": 0,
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
hcloud OCR RecognizeBankReceipt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.bank_receipt_count
    integer    Number of Bank Receipt
  result.bank_receipt_list.[N].kv_pair_count
    integer    Count of key-value pairs
  result.bank_receipt_list.[N].bank_receipt_location.[N].[N]
    array<integer>    List of location information about a bank receipt
  result.bank_receipt_list.[N].kv_pair_list.[N].key
    string    key in a key-value pair, for example, "name" in "Name: Xiao Ming"
  result.bank_receipt_list.[N].kv_pair_list.[N].value
    string    Value in a key-value pair, for example, Xiao Ming in "Name: Xiao Ming"
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "bank_receipt_count": 2,
    "bank_receipt_list": [
      {
        "bank_receipt_location": [
          [
            44,
            34
          ],
          [
            1063,
            34
          ],
          [
            1063,
            393
          ],
          [
            44,
            393
          ]
        ],
        "kv_pair_count": 2,
        "kv_pair_list": [
          {
            "key": "Key recognized from the image",
            "value": "Value recognized from the image"
          },
          {
            "key": "Key recognized from the image",
            "value": 20230511
          }
        ]
      },
      {
        "bank_receipt_location": [
          [
            40,
            456
          ],
          [
            1063,
            456
          ],
          [
            1062,
            821
          ],
          [
            40,
            821
          ]
        ],
        "kv_pair_count": 5,
        "kv_pair_list": [
          {
            "key": "Key recognized from the image",
            "value": "Value recognized from the image"
          },
          {
            "key": "Key recognized from the image",
            "value": 20230512
          },
          {
            "key": "Key recognized from the image",
            "value": 604914889863
          },
          {
            "key": "Key recognized from the image",
            "value": "Value recognized from the image"
          },
          {
            "key": "Key recognized from the image",
            "value": "Value recognized from the image"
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
