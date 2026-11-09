# RecognizeDriverLicense

This API detects extracts text from images of both the primary and secondary pages of driver's licenses and converts the text into an editable JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/driver-license`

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
  --return_issuing_authority
    optional    boolean    body    Whether to return the issuing authority. The options are:
    true:The issuing authority will be returned.
    false:The issuing authority will not be returned.
    
    If not specified, the system does not return the issuing authority by default. If a non-Boolean value is entered, an error message "AIS.0101" will be displayed, indicating that the parameter is invalid.
  --return_text_location
    optional    boolean    body    Location of a text block. The options are:
    - true:All text blocks will be returned.
    - false:Text blocks will not be returned.
    
    If this parameter is not specified, the system does not return the location of any text blocks by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --side
    optional    string    body    Whether the primary or secondary page of a driver's license is detected.
    - front:primary page of a driver's license
    - back:secondary page of a driver's license
    - double_side: both pages of a driver's license
    
    > Note:If left blank or not included, the system automatically recognizes the primary page of the vehicle license. To ensure accuracy, you are advised to set this parameter.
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

Run `hcloud OCR RecognizeDriverLicense --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeDriverLicense --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_issuing_authority": true,
    "return_text_location": true,
    "side": "string",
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
hcloud OCR RecognizeDriverLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    Driver's license type. The options are:
    - normal: driver's license in paper
    - electronic: electronic driver's license
  result.number
    string    Driver's license number
  result.name
    string    Name
  result.sex
    string    Gender
  result.nationality
    string    Nationality
  result.address
    string    Address
  result.birth
    string    Date of birth
  result.issue_date
    string    Date of issue
  result.class
    string    Driving class
  result.valid_from
    string    Effective date of the driver's license
  result.valid_to
    string    Expiration date of the driver's license
  result.issuing_authority
    string    Issuing authority
  result.file_number
    string    File number
  result.record
    string    Records
  result.accumulated_scores
    string    Accumulated penalty points
  result.status.[N]
    array<string>    Status
  result.generation_date
    string    Time when the license is generated
  result.current_time
    string    Current time
  result.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
  result.front.type
    string    Driver's license type. The options are:
    - normal: driver's license in paper
    - electronic: electronic driver's license
  result.front.number
    string    Driver's license number
  result.front.name
    string    Name
  result.front.sex
    string    Gender
  result.front.nationality
    string    Nationality
  result.front.address
    string    Address
  result.front.birth
    string    Date of birth
  result.front.issue_date
    string    Date of issue
  result.front.class
    string    Driving class
  result.front.valid_from
    string    Effective date of the driver's license
  result.front.valid_to
    string    Expiration date of the driver's license
  result.front.issuing_authority
    string    Issuing authority
  result.front.accumulated_scores
    string    Accumulated penalty points
  result.front.status.[N]
    array<string>    Status
  result.front.generation_date
    string    Time when the license is generated
  result.front.current_time
    string    Current time
  result.front.file_number
    string    File number
    > Note: This parameter is returned only when the driver's license type is paper.
  result.front.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
  result.back.type
    string    Driver's license type. The options are:
    - normal: driver's license in paper
    - electronic: electronic driver's license
  result.back.number
    string    Driver's license number
  result.back.name
    string    Name
  result.back.issuing_authority
    string    Issuing authority
  result.back.address
    string    Address
  result.back.file_number
    string    File number
    > Note: This parameter is returned only when the driver's license type is paper.
  result.back.record
    string    Records
  result.back.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "back": {
      "file_number": "4403XXXXXXXX",
      "name": "Name recognized from the image",
      "number": "362XXXXXXXXXXXXXXXX",
      "record": "Record recognized from the image",
      "type": "normal"
    },
    "front": {
      "address": "Address recognized from the image",
      "birth": "2000-03-06",
      "class": "C1",
      "issue_date": "2000-03-06",
      "name": "Name recognized from the image",
      "nationality": "Nationality recognized from the image",
      "number": "362XXXXXXXXXXXXXXXX",
      "sex": "Gender recognized from the image",
      "type": "normal",
      "valid_from": "2004-08-26",
      "valid_to": "2034-08-26"
    }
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
