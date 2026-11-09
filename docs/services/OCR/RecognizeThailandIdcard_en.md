# RecognizeThailandIdcard

Thailand ID Card recognizes characters on a Thailand-issued national registration card and returns the structured result in JSON format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/thailand-id-card`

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
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --return_idcard_type
    optional    boolean    body    Whether to return the ID card type. Possible values are as follows:
    
    - true: The ID card type is returned, including the original ID card,the copy of the ID card and the screen remake of the ID card.
    
    - false: The ID card type is not returned.
  --return_portrait_image
    optional    boolean    body    Whether to return the head portrait. Possible values are as follows: 
    
    - true: The Base64 code of the head portrait on the ID card is returned.
    
    - false:  The Base64 code of the head portrait on the ID card is not returned.
    
    If this parameter is not set, the default value false is used so that the Base64 code of the head portrait on the ID card is not returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the head portrait on the ID card. Possible values are as follows: 
    
    - true: The location of the head portrait on the ID card is returned.
    
    - false: The location of the head portrait on the ID card is not returned.
  --return_text_location
    optional    boolean    body    Whether to return the location of the text block area. Possible values are as follows:
    - true: return each text block area.
    - false: The text block area is not returned.
    If this parameter is not specified, the system does not return the text block area by default. If the input parameter is not of the Boolean type, an invalid parameter error is reported.
  --side
    optional    string    body    - front: front of an ID card
    
    - back: back of an ID card
    
    If this parameter is left empty or not included, the system automatically recognizes whether the image is the front or back of an ID card. To ensure accuracy, set this parameter.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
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

Run `hcloud OCR RecognizeThailandIdcard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeThailandIdcard --skeleton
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
hcloud OCR RecognizeThailandIdcard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.type
    string    ID type,"normal" indicates a common Thai document, and "pink" indicates a foreigner's identity document.
  result.name_en
    string    English name
  result.ref_number
    string    Refer to the code.
  result.side
    string    Front or back of an ID card. Possible values are front or back.
  result.id_number
    string    ID number
  result.name_th
    string    Thai name
  result.first_name_en
    string    English given name
  result.last_name_en
    string    English surname
  result.date_of_birth_th
    string    Date of birth, in Thai
  result.date_of_birth_en
    string    Date of birth, in English
  result.religion_th
    string    Religion
  result.address_th
    string    Address on the ID card
  result.date_of_issue_th
    string    Date of issue, in Thai
  result.date_of_issue_en
    string    Date of issue, in English
  result.date_of_expiry_th
    string    Date of expiry, in Thai
  result.date_of_expiry_en
    string    Date of expiry, in English
  result.serial_number
    string    Serial number
  result.card_number
    string    ID number on the back of the ID card
  result.laser_number
    string    Laser code
  result.confidence.id_number
    number    ID number confidence
  result.confidence.name_th
    number    Thai name confidence
  result.confidence.name_en
    number    English name confidence
  result.confidence.ref_number
    number    Confidence of the reference code
  result.confidence.first_name_en
    number    English given name confidence
  result.confidence.last_name_en
    number    English surname confidence
  result.confidence.date_of_birth_th
    number    Date of birth, in Thai confidence
  result.confidence.date_of_birth_en
    number    Date of birth, in English confidence
  result.confidence.religion_th
    number    Religion confidence
  result.confidence.address_th
    number    Address on the ID card confidence
  result.confidence.date_of_issue_th
    number    Date of issue, in Thai confidence
  result.confidence.date_of_issue_en
    number    Date of issue, in English confidence
  result.confidence.date_of_expiry_th
    number    Date of expiry, in Thai confidence
  result.confidence.date_of_expiry_en
    number    Date of expiry, in English confidence
  result.confidence.serial_number
    number    Serial number confidence。
  result.confidence.card_number
    number    ID number on the back of the ID card confidence
  result.confidence.laser_number
    number    Laser code confidence。
  result.portrait_image
    string    Base64 code of the head portrait
    
    This parameter is available only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the head portrait on the original image
  result.idcard_type
    string    ID card type. Possible values are as follows:
    
    - normal: original ID card
    
    - copy: copy of the ID card
    
    - screen: screen remake of the ID card
    
    This parameter is available only when return_idcard_type is set to true.
  result.text_location
    object    Corresponds to all field positions identified in the original image, including the two-dimensional coordinates (x, y) of the four vertices of all text areas.
    The image coordinate system is used. The coordinate origin is the upper left corner of the image, the x-axis is horizontal, and the y-axis is vertical.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address_th": "XXXXX",
    "confidence": {
      "address_th": 0.624,
      "date_of_birth_en": 0.9997,
      "date_of_birth_th": 0.9996,
      "date_of_expiry_en": 0.61,
      "date_of_expiry_th": 0.9969,
      "date_of_issue_en": 1,
      "date_of_issue_th": 1,
      "first_name_en": 0.998,
      "id_number": 0.9999,
      "last_name_en": 0.9997,
      "name_th": 0.9994,
      "religion_th": 0.686,
      "serial_number": 0.9887
    },
    "date_of_birth_en": "5 Feb. 1950",
    "date_of_birth_th": "5 ก.พ. 2493",
    "date_of_expiry_en": "22 Feb. 2018",
    "date_of_expiry_th": "22 ก.พ. 2561",
    "date_of_issue_en": "4 Mar. 2011",
    "date_of_issue_th": "XX",
    "first_name_en": "XX",
    "id_number": "X XXXX XXXXX XX X",
    "idcard_type": "normal",
    "last_name_en": "XX",
    "name_th": "XXX",
    "portrait_image": "/9j/4AA...",
    "portrait_location": [
      [
        576,
        237
      ],
      [
        741,
        237
      ],
      [
        739,
        430
      ],
      [
        574,
        431
      ]
    ],
    "religion_th": "XX",
    "serial_number": "XXXX-XX-XXXXX",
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
