# RecognizeHouseholdRegister

This API detects and extracts text from images of household registers and converts the text into a structured JSON format.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/household-register`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public HTTP/HTTPS URL, for example, https://support.huaweicloud.com/api-ocr/zh-cn_image_0000001079447456.png
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

```bash
hcloud OCR RecognizeHouseholdRegister --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].type
    string    Type. The options can be Home page or Registration page.
  result.[N].location.[N].[N]
    array<integer>    List of location information about a household register
  result.[N].content.name
    string    Name
  result.[N].content.householder_relationship
    string    Householder or relationship with the householder
  result.[N].content.former_name
    string    Former name
  result.[N].content.sex
    string    Gender
  result.[N].content.birthplace
    string    Birth place
  result.[N].content.ethnicity
    string    Ethnicity
  result.[N].content.origin_place
    string    Place of origin
  result.[N].content.birth_date
    string    Date of birth
  result.[N].content.other_address
    string    Other residential addresses in the city (county)
  result.[N].content.religious_belief
    string    Religious belief
  result.[N].content.id_card_number
    string    Citizen ID No.
  result.[N].content.height
    string    Height
  result.[N].content.blood_type
    string    Blood type
  result.[N].content.education
    string    Educational background
  result.[N].content.marital_status
    string    Marital status
  result.[N].content.military_service_status
    string    Military service status
  result.[N].content.work_place
    string    Military service status
  result.[N].content.occupation
    string    Occupation
  result.[N].content.migrated_to_city
    string    When and from where migrated to this city (county)
  result.[N].content.migrated_to_address
    string    When and from where migrated to this address
  result.[N].content.registrar_signature_seal
    string    Signature/Seal of the registrar
  result.[N].content.registration_date
    string    Registration date
  result.[N].content.household_type
    string    Household type
  result.[N].content.household_number
    string    Household number
  result.[N].content.householder_name
    string    Householder name This parameter is included when type is set to Home page.
  result.[N].content.community
    string    Community This parameter is included when type is set to Home page.
  result.[N].content.address
    string    Address This parameter is included when type is set to Home page.
  result.[N].content.issue_date
    string    Date of issue This parameter is included when type is set to Home page.
  result.[N].content.police_station
    string    Household registration authority This parameter is included when type is set to Home page.
  result.[N].confidence.{*}
    number    Confidence of each field in content. The value ranges from 0 to 1.A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "content": {
        "birth_date": "199xx8x16x",
        "birthplace": "xxx",
        "blood_type": "B",
        "education": "xxx",
        "ethnicity": "xx",
        "former_name": "xxx",
        "height": "xxx",
        "household_number": "xxxx32467",
        "household_type": "xxx",
        "householder_relationship": "xxx",
        "id_card_number": "xxxx",
        "marital_status": "xxx",
        "migrated_to_address": "xxx",
        "migrated_to_city": "xxx",
        "military_service_status": "xxx",
        "name": "zhang san",
        "occupation": "xxx",
        "origin_place": "xxx",
        "other_address": "xxx",
        "registrar_signature_seal": "xxx",
        "registration_date": "201xxxxx30x",
        "religious_belief": "xxx",
        "sex": "x",
        "work_place": "xxx"
      },
      "location": [
        [
          24,
          372
        ],
        [
          528,
          372
        ],
        [
          528,
          738
        ],
        [
          24,
          738
        ]
      ],
      "type": "Registration page"
    },
    {
      "content": {
        "address": "xxx",
        "community": "xxx Community Neighborhood Committee",
        "household_number": "xxxx32467",
        "household_type": "xxx",
        "householder_name": "zhangsan",
        "issue_date": "201xxxx30x",
        "police_station": "xxx",
        "registrar_signature_seal": "xxx"
      },
      "location": [
        [
          2,
          4
        ],
        [
          502,
          4
        ],
        [
          502,
          367
        ],
        [
          2,
          367
        ]
      ],
      "type": "Home page"
    }
  ]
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
