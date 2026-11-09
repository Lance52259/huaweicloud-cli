# RecognizeBusinessCard

This API detects and extracts text from images of business cards and converts the text into a structured JSON format. It can extract structured information from various types of business cards. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/business-card`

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
    optional    boolean    body    Whether to align the tilted image. The options are:
    - true：The tilted image will be aligned.
    - false：The tilted image will not be aligned.
    
    An image tilted to any angle can be aligned. If this parameter is not specified, false is used by default.
    If the image to be recognized is tilted, you are advised to set this parameter to true.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_adjusted_image
    optional    boolean    body    Whether to return the Base64 encoded string of the corrected business card image. The options are:
    - true：The Base64 encoded string will be returned.
    - false：The Base64 encoded string will not be returned.
    
    If not specified, false is used by default.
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

Run `hcloud OCR RecognizeBusinessCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeBusinessCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_direction": true,
    "image": "string",
    "return_adjusted_image": true,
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
hcloud OCR RecognizeBusinessCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name.[N]
    array<string>    Name
  result.title.[N]
    array<string>    Job title
  result.company.[N]
    array<string>    Company
  result.department.[N]
    array<string>    Department
  result.phone.[N]
    array<string>    Mobile number
  result.address.[N]
    array<string>    Address
  result.email.[N]
    array<string>    Email address
  result.fax.[N]
    array<string>    Fax
  result.postcode.[N]
    array<string>    Postcode
  result.website.[N]
    array<string>    Company website
  result.extra_info_list.[N].item
    string    Value of key, for example, qq, wechat, alipay, bank, etc.
  result.extra_info_list.[N].value
    string    Value of value, for example, qq, wechat, alipay, bank, etc.
  result.extra_info_list.[N].note.[N]
    array<string>    Additional information associated with item. If the value of item is bank, the first value is the account name by default, and the second value is the bank name.
  result.adjusted_image
    string    Base64 encoded string of the corrected business card image
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": [
      "Address recognized from the image"
    ],
    "company": [
      "Company recognized from the image"
    ],
    "department": [
      "Department recognized from the image"
    ],
    "email": [
      "zhangsan@huawei.com"
    ],
    "extra_info_list": [
      {
        "item": "qq",
        "note": [],
        "value": "24242523"
      },
      {
        "item": "qq",
        "note": [],
        "value": "54363654"
      },
      {
        "item": "wechat",
        "note": [],
        "value": "13425642564"
      },
      {
        "item": "alipay",
        "note": [
          "Name recognized from the image"
        ],
        "value": "54454@qq.com"
      },
      {
        "item": "bank",
        "note": [
          "xx",
          "xx"
        ],
        "value": "6217866200004973114"
      },
      {
        "item": "bank",
        "note": [
          "xx",
          "xx"
        ],
        "value": "6217866200004973114"
      }
    ],
    "fax": [
      "0755 66542642"
    ],
    "name": [
      "Name recognized from the image"
    ],
    "phone": [
      "+86 189 2221 5230",
      "0755 545353232"
    ],
    "postcode": [],
    "title": [
      "Job title recognized from the image"
    ],
    "website": [
      "www.huaweicloud.com"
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
