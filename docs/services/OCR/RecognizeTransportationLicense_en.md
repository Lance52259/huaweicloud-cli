# RecognizeTransportationLicense

This API detects and extracts text from the first page of images of transportation licenses and converts the text into a structured JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/transportation-license`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain an enterprise project ID, log in to the [Enterprise Project Management Service](https://console-intl.huaweicloud.com/eps/?region=cn-north-4#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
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
  --return_adjusted_image
    optional    boolean    body    Whether to return the transportation license (Base64). The default value is false. The options are:
    
    - true: The transportation license (Base64) is returned.
    - false: The transportation license (Base64) is not returned.
  --return_image_location
    optional    boolean    body    Whether to return the coordinates of the transportation license in the original image. The default value is false. The options are:
    
    - true: The coordinates of the transportation license in the original image are returned.
    - false: The coordinates of the transportation license in the original image are not returned.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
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

Run `hcloud OCR RecognizeTransportationLicense --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeTransportationLicense --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_adjusted_image": true,
    "return_image_location": true,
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
hcloud OCR RecognizeTransportationLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.owner_name
    string    Owner's name
  result.license_number
    string    Transportation license number
  result.vehicle_number
    string    License plate number
  result.vehicle_type
    string    Vehicle type
  result.maximum_capacity
    string    Tonnage (seats)
  result.vehicle_size
    string    Vehicle dimensions
  result.issuing_authority
    string    Issuing authority.
  result.issue_date
    string    Date of issue.
  result.owner_address
    string    Owner's address.
  result.economic_type
    string    Economic type.
  result.business_certificate
    string    Business license number.
  result.business_scope
    string    Business scope.
  result.expiry_date
    string    Expiry date.
  result.review_expiry_date
    string    Review expiry date.
  result.assessed_technical_level
    string    Assessed technical level.
  result.image_location.[N].[N]
    array<integer>    Coordinates of the transportation license in the original image.
  result.adjusted_image
    string    Base64-encoded string of the transportation license image. This field is returned only when return_adjusted_image is set to true.
  result.is_temporary_certificate
    boolean    Whether the certificate is to be processed. The value can be:
    - true: It is to be processed
    -	false: Non-waiting proof
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
    Note:
    - Fields with confidence calculated correspond to the fields in the returned result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "assessed_technical_level": "Level 2 August 20xx",
    "confidence": {
      "assessed_technical_level": 0.8959,
      "expiry_date": 0.8526,
      "issue_date": 0.8969,
      "issuing_authority": 0.9983,
      "license_number": 0.9988,
      "maximum_capacity": 0.9793,
      "owner_name": 0.9963,
      "review_expiry_date": 0.9112,
      "vehicle_number": 0.9999,
      "vehicle_size": 0.9671,
      "vehicle_type": 0.918
    },
    "expiry_date": "August xx, 2024",
    "issue_date": "2014-11-16",
    "issuing_authority": "Issuing authority recognized from the image",
    "license_number": "License number recognized from the image",
    "maximum_capacity": "Maximum capacity recognized from the image",
    "owner_name": "Owner's name recognized from the image",
    "review_expiry_date": "August 20xx",
    "vehicle_number": "Vehicle number recognized from the image",
    "vehicle_size": "Vehicle size recognized from the image",
    "vehicle_type": "Vehicle type recognized from the image"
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
