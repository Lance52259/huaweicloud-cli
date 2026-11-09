# RecognizeVietnamIdCard

Detects and extracts text from Vietnam-issued citizen identity cards and converts the text into a structured format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/vietnam-id-card`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain the enterprise project ID, log in to the [Enterprise Project Management Service](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --return_idcard_type
    optional    boolean    body    Whether to return the ID card type. The options are as follows:
    - true: The ID card type will be returned, indicating that the ID card is the original ID card or copy of the original ID card.
    - false: The ID card type will not be returned.
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait. The options are as follows:
    - true: The Base64 code of the portrait on the ID card will be returned.
    - false: The Base64 code will not be returned.
    
    If this parameter is not specified, false is used by default. In this case, the Base64 code of the portrait on the ID card will not be returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the portrait on the ID card. The options are as follows:
    - true: The location of the portrait on the ID card will be returned.
    - false: The location of the portrait on the ID card will not be returned.
  --return_text_location
    optional    boolean    body    Location of a text block. The options are as follows:
    - true: The locations of all text blocks will be returned.
    - false: The locations of all text blocks will not be returned.
    
    If this parameter is not specified, the system does not return the text block location by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --side
    optional    string    body    Side of an ID card image. The options are as follows:
    - front: front side of the Vietnam ID card
    - back: rear side of the Vietnam ID card
    
    If this parameter is left blank or unavailable, the system automatically detects the side of the ID card image. You are advised to set this parameter for higher recognition accuracy.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels.  Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use data stored on OBS, you need to authorize the OCR service to access OBS. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeVietnamIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeVietnamIdCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_idcard_type": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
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
hcloud OCR RecognizeVietnamIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.side
    string    Side of the ID card. The value can be front or back.
  result.number
    string    Card number.
  result.full_name
    string    Name.
  result.birth_date
    string    Date of birth.
  result.sex
    string    Gender.
  result.nationality
    string    Nationality.
  result.origin_place
    string    Place of origin.
  result.residence_place
    string    Residence.
  result.expiry_date
    string    Validity period.
  result.personal_identification
    string    Personal identification. This parameter is returned when side is set to back.
  result.issue_date
    string    Issuance date. This parameter is returned when side is set to back.
  result.machine_code1
    string    Machine code in the second line on the back of the ID card. This parameter is returned when side is set to back.
  result.machine_code2
    string    Machine code in the first line on the back of the ID card. This parameter is returned when side is set to back.
  result.machine_code3
    string    Machine code in the third line on the back of the ID card. This parameter is returned when side is set to back.
  result.confidence
    object    Confidence of related fields. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
  result.portrait_image
    string    Base64 code of the portrait when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location.
  result.idcard_type
    string    ID card type returned when return_idcard_type is set to true. normal indicates the original ID card, copy indicates the copy of the ID card, and screen indicates a recapture of an ID card image on the screen.
  result.text_location
    object    Locations of all fields identified on the original image, including the two-dimensional coordinates (x, y) of the four vertices in all text areas. The image coordinate system is used. The origin is at the upper left corner of the image. The x axis is horizontal, and the y axis is vertical.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth_date": "08-08-1980",
    "confidence": {
      "birth_date": 0.9998,
      "expiry_date": 0.9995,
      "full_name": 0.9983,
      "nationality": 0.9999,
      "number": 0.9993,
      "origin_place": 0.9855,
      "residence_place": 0.9984,
      "sex": 0.9999
    },
    "expiry_date": "08/07/2030",
    "full_name": "VŨ THỊ HẢI YẾN",
    "idcard_type": "normal",
    "nationality": "Việt Nam",
    "number": "784-1995-xxxxxxx-4",
    "origin_place": "Giới Phiên Thành phố Yên Bái Yên Bải",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAA...",
    "portrait_location": [
      [
        217,
        359
      ],
      [
        582,
        360
      ],
      [
        573,
        882
      ],
      [
        199,
        885
      ]
    ],
    "residence_place": "Thôn Ngòi Châu Giới Phiên Thành phố Yên Bái Yên Bái",
    "sex": "Nữ",
    "side": "front"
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
