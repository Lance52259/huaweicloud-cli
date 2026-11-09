# RecognizeVehicleLicense

This API detects extracts text from images of both the primary and secondary pages of vehicle licenses and converts the text into an editable JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/vehicle-license`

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
  --alarm
    optional    boolean    body    Whether to return the alarm information of paper vehicle license images. The options are:
    - true: Return the alarm information of paper vehicle license images.
    - false: Not return the alarm information of paper vehicle license images.
    If this parameter is not set, the system does not return alarm information by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --recognize_electronic_license
    optional    boolean    body    Whether to support recognition of electronic vehicle licenses. Value range:
    
    - true: Support recognition of electronic vehicle licenses.
    
    - false: Do not support recognition of electronic vehicle licenses.
    
    By default, electronic vehicle license recognition is not supported. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --return_issuing_authority
    optional    boolean    body    Whether to return the issuing authority. The options are:
    - true: The issuing authority will be returned.
    - false: The issuing authority will not be returned.
    
    > Note: 
    - If not specified, the system does not return the issuing authority by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --return_text_location
    optional    boolean    body    Location of a text block. Value range:
    
    - true: All text blocks will be returned.
    
    - false: Text blocks will not be returned.
    
    If this parameter is not specified, the system does not return the location of any text blocks by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --side
    optional    string    body    Whether the primary or secondary page of a vehicle license is detected
    - front: primary page of a vehicle license
    
    - back: secondary page of a vehicle license
    
    - double_side: both pages of a vehicle license
    
    > Note: If left blank or not included, the system automatically recognizes the primary page of the vehicle license. To ensure accuracy, you are advised to set this parameter.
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

Run `hcloud OCR RecognizeVehicleLicense --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeVehicleLicense --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm": true,
    "image": "string",
    "recognize_electronic_license": true,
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
hcloud OCR RecognizeVehicleLicense --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    Type of vehicle license:
    
    - normal: Paper vehicle license.
    
    - electronic: Electronic vehicle license.
  result.number
    string    License plate number
  result.vehicle_type
    string    Vehicle type
  result.name
    string    Owner of the vehicle
  result.address
    string    Address
  result.use_character
    string    Purpose of license
  result.model
    string    Model of the vehicle
  result.engine_no
    string    Engine number
  result.vin
    string    Vehicle identification number (VIN)
  result.register_date
    string    Registration date
  result.issue_date
    string    Date of issue
  result.issuing_authority
    string    Issuing authority
  result.file_no
    string    File number
  result.approved_passengers
    string    Approved passenger capacity
  result.gross_mass
    string    Gross mass
  result.unladen_mass
    string    Unladen mass
  result.approved_load
    string    Approved load
  result.dimension
    string    Overall dimensions
  result.traction_mass
    string    Traction mass
  result.remarks
    string    Remarks
  result.inspection_record
    string    Inspection record
  result.code_number
    string    Barcode
  result.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
    
    This parameter is returned only when return_text_location is set to true.
  result.energy_type
    string    Energy type
  result.color
    string    Vehicle body color.
  result.mandatory_scrapping_date
    string    Mandatory scrapping date.
  result.status.[N]
    array<string>    Status.
  result.front.number
    string    License plate number
  result.front.vehicle_type
    string    Vehicle type
  result.front.name
    string    Owner of the vehicle
  result.front.address
    string    Address
  result.front.use_character
    string    Purpose of license
  result.front.model
    string    Model of the vehicle
  result.front.vin
    string    Vehicle identification number (VIN)
  result.front.engine_no
    string    Engine number
  result.front.register_date
    string    Registration date
  result.front.issue_date
    string    Date of issue
  result.front.issuing_authority
    string    Issuing authority
  result.front.text_location
    object    Position of a text box in the original image. Coordinates of the upper left, upper right, lower right, and lower left points are returned.
    This parameter is returned only when return_text_location is set to true.
  result.front.alarm_result.detect_blocking_within_border_result
    boolean    Whether the vehicle license in the image is blocked within its borders. The options are:
    true: The vehicle license in the image is blocked within its borders.
    false: The vehicle license in the image is not blocked within its borders.
  result.front.alarm_result.detect_border_integrity_result
    boolean    Whether the borders of the vehicle license in the image are incomplete. The options are:
    true: The borders are incomplete.
    false: The borders are complete.
  result.front.alarm_confidence.blocking_within_border_score
    integer    Alarm score for whether the vehicle license is blocked within its borders. The higher the score, the more likely it is that the vehicle license is blocked within its borders.
  result.front.alarm_confidence.border_integrity_score
    integer    Alarm score for whether vehicle license borders are incomplete. The higher the score, the more likely it is that the vehicle license borders are incomplete.
  result.back.number
    string    License plate number
  result.back.file_no
    string    File number
  result.back.approved_passengers
    string    Approved passenger capacity
  result.back.gross_mass
    string    Gross mass
  result.back.unladen_mass
    string    Unladen mass
  result.back.approved_load
    string    Approved load
  result.back.dimension
    string    Overall dimensions
  result.back.traction_mass
    string    Traction mass
  result.back.remarks
    string    Remarks
  result.back.inspection_record
    string    Inspection record
  result.back.code_number
    string    Barcode
  result.back.energy_type
    string    Energy type
  result.back.text_location
    object    Position of a text box in the original image. Coordinates of the upper left, upper right, lower right, and lower left points are returned.
    This parameter is returned only when return_text_location is set to true.
  result.back.alarm_result.detect_blocking_within_border_result
    boolean    Whether the vehicle license in the image is blocked within its borders. The options are:
    true: The vehicle license in the image is blocked within its borders.
    false: The vehicle license in the image is not blocked within its borders.
  result.back.alarm_result.detect_border_integrity_result
    boolean    Whether the borders of the vehicle license in the image are incomplete. The options are:
    true: The borders are incomplete.
    false: The borders are complete.
  result.back.alarm_confidence.blocking_within_border_score
    integer    Alarm score for whether the vehicle license is blocked within its borders. The higher the score, the more likely it is that the vehicle license is blocked within its borders.
  result.back.alarm_confidence.border_integrity_score
    integer    Alarm score for whether vehicle license borders are incomplete. The higher the score, the more likely it is that the vehicle license borders are incomplete.
  result.alarm_result.detect_blocking_within_border_result
    boolean    Whether the vehicle license in the image is blocked within its borders. The options are:
    true: The vehicle license in the image is blocked within its borders.
    false: The vehicle license in the image is not blocked within its borders.
  result.alarm_result.detect_border_integrity_result
    boolean    Whether the borders of the vehicle license in the image are incomplete. The options are:
    true: The borders are incomplete.
    false: The borders are complete.
  result.alarm_confidence.blocking_within_border_score
    integer    Alarm score for whether the vehicle license is blocked within its borders. The higher the score, the more likely it is that the vehicle license is blocked within its borders.
  result.alarm_confidence.border_integrity_score
    integer    Alarm score for whether vehicle license borders are incomplete. The higher the score, the more likely it is that the vehicle license borders are incomplete.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "Address recognized from the image",
    "approved_load": "",
    "approved_passengers": "7",
    "code_number": "*8800000666688*",
    "dimension": "4765×1795×1665mm",
    "engine_no": "27786XD",
    "file_no": "880008886666",
    "gross_mass": "2250kg",
    "inspection_record": "Inspection record recognized from the image",
    "issue_date": "2013-05-08",
    "model": "Model recognized from the image",
    "name": "Name recognized from the image",
    "number": "License plate number recognized from the image",
    "register_date": "2013-05-08",
    "remarks": "",
    "traction_mass": "",
    "unladen_mass": "1237kg",
    "use_character": "Use character recognized from the image",
    "vehicle_type": "Small ordinary passenger car",
    "vin": "LXDB8CDH0998998"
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
