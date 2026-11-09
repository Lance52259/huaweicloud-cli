# RecognizeMyanmarIdcard

Myanmar ID Card recognizes information on Myanmar-issued national registration cards.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/myanmar-id-card`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --convert_unicode
    optional    boolean    body    - true: The output is in the unicode format.
    
    - false: The output is in the zawgyi format.
    
    If this parameter is left blank or does not exist, the output format is zawgyi by default.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --return_confidence
    optional    boolean    body    Whether to return the confidence. Possible values are as follows:
    
    - true: Return the confidence.
    
    - false: Do not return the confidence.
    
    If this parameter is not specified, the system does not return the confidence by default. If the input parameter is not of the Boolean type, an error message is displayed, indicating that the parameter is invalid.
  --return_idcard_type
    optional    boolean    body    Whether to return the ID card type. Possible values are as follows:
    
    - true:The ID card type is returned, including the original ID card and the copy of the ID card.
    
    - false:The ID card type is not returned.
  --return_portrait_image
    optional    boolean    body    Whether to return the head portrait. Possible values are as follows:
    
    - true: The Base64 code of the head portrait on the ID card is returned.
    
    - false: The Base64 code of the head portrait on the ID card is not returned.
    
    If this parameter is not set, the default value false is used so that the Base64 code of the head portrait on the ID card is not returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the head portrait on the ID card. Possible values are as follows:
    
    - true: The location of the head portrait on the ID card is returned.
    
    - false: The location of the head portrait on the ID card is not returned.
  --return_translation
    optional    boolean    body    Whether to return translation information. Possible values are as follows:
    
    - true: The translation information is returned.
    
    - false: The translation information is not returned.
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

Run `hcloud OCR RecognizeMyanmarIdcard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeMyanmarIdcard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "convert_unicode": true,
    "image": "string",
    "return_confidence": true,
    "return_idcard_type": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
    "return_translation": true,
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
hcloud OCR RecognizeMyanmarIdcard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.side
    string    Front or back of a national registration card. Possible values are front or back.
  result.class
    string    ID card type. Possible values are as follows:
    - new_version: new version of ID card
    - old_version: old version of ID card
  result.nrc_id
    string    ID number
  result.issue_date
    string    Date of issue
  result.name
    string    Name
  result.father_name
    string    Father's name
  result.birth
    string    Date of birth
  result.bloodlines_religion
    string    Ethnic group or religion
  result.height
    string    Height
  result.blood_group
    string    Blood type
  result.card_id
    string    National registration card number on the back
  result.nrc_id_back
    string    National registration card ID on the back
  result.profession
    string    Occupation
  result.address
    string    Address
  result.confidence.nrc_id
    number    ID number confidence
  result.confidence.issue_date
    number    Date of issue confidence
  result.confidence.name
    number    Name confidence
  result.confidence.birth
    number    Date of birth confidence
  result.confidence.bloodlines_religion
    number    Ethnic group or religion confidence
  result.confidence.height
    number    Height confidence
  result.confidence.blood_group
    number    Blood type confidence
  result.confidence.card_id
    number    National registration card number on the back confidence
  result.confidence.nrc_id_back
    number    National registration card ID on the back confidence
  result.confidence.profession
    number    Occupation confidence
  result.confidence.address
    number    Address confidence
  result.portrait_image
    string    Base64 code of the head portrait
    This parameter is available only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the head portrait on the original image
  result.idcard_type
    string    ID card type. Possible values are as follows:
    
    - normal: original ID card
    
    - copy: copy of the ID card
    
    This parameter is available only when return_idcard_type is set to true.
  result.translation_info.name_translation
    string    Name translation. This parameter is returned only when return_translation is set to true.
  result.translation_info.father_name_translation
    string    Translation of the father's name. This parameter is returned only when return_translation is set to true.
  result.translation_info.nrc_id_translation
    string    Translation of the ID card number. This parameter is returned only when return_translation is set to true.
  result.translation_info.birth_translation
    string    Birth date translation. This parameter is returned only when return_translation is set to true.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth": "၁၄.၁၀.၁၉၉၁",
    "blood_group": "ဘီ",
    "bloodlines_religion": "ဗမာ၊ဗုဒ္ဓ",
    "class": "new_version",
    "confidence": {
      "birth": 0.5216,
      "blood_group": 0.7541,
      "bloodlines_religion": 0.9774,
      "height": 0.7526,
      "issue_date": 0.5385,
      "name": 0.6641,
      "nrc_id": 0.7514
    },
    "father_name": "XXX",
    "height": "၅'၅\\",
    "idcard_type": "normal",
    "issue_date": "၂၀.၉.၂၀၁၁",
    "name": "XXXX",
    "nrc_id": "XXXXXXXX",
    "portrait_image": "/9j/4AA...",
    "portrait_location": [
      [
        106,
        178
      ],
      [
        369,
        181
      ],
      [
        366,
        448
      ],
      [
        108,
        445
      ]
    ],
    "side": "front",
    "translation_info": {
      "birth_translation": "7.5.1992",
      "father_name_translation": "U Thein Po",
      "name_translation": "Ma Sandar Phy",
      "nrc_id_translation": "9/MaKhaNa(C)251959"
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
