# RecognizeQualificationCertificate

This API detects and extracts key text from images of road transportation qualification certificates and converts the text into a structured format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/transportation-qualification-certificate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

```bash
hcloud OCR RecognizeQualificationCertificate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.id_number
    string    ID number. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.assessment_date
    string    Assessment date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.certificate_number
    string    Transportation qualification certificate number
  result.file_number
    string    Archive No. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.union_card_number
    string    Fujian public transportation card No. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.continuing_education_info
    string    Continuing education information. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.sex
    string    Gender. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.phone_number
    string    Mobile number. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.registration_date
    string    Registration date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.work_unit
    string    Company. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.integrity_assessment_info
    string    Integrity assessment information. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.nationality
    string    Nationality. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.name
    string    Name
  result.address
    string    Address
  result.driving_class
    string    Type of driveable vehicle. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.issuing_authority
    string    Issuing authority. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.birth_date
    string    Date of birth. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.qualification_category_list.[N].category
    string    Qualification category. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.qualification_category_list.[N].initial_issue_date
    string    Initial issue date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.qualification_category_list.[N].issue_date
    string    Validity start date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.qualification_category_list.[N].expiry_date
    string    Validity expiration date
  result.confidence.id_number
    number    Confidence of the ID number
  result.confidence.assessment_date
    number    Confidence of the assessment time
  result.confidence.certificate_number
    number    Confidence of the qualification certificate number
  result.confidence.file_number
    number    Confidence of the archive No.
  result.confidence.union_card_number
    number    Confidence of the Fujian public transportation card number
  result.confidence.continuing_education_info
    number    Confidence of continuing education information
  result.confidence.sex
    number    Confidence of the gender
  result.confidence.phone_number
    number    Confidence of the mobile number
  result.confidence.registration_date
    number    Confidence of the registration date
  result.confidence.work_unit
    number    Confidence of the company
  result.confidence.integrity_assessment_info
    number    Confidence of the integrity assessment information
  result.confidence.nationality
    number    Confidence of the nationality
  result.confidence.name
    number    Confidence of the name
  result.confidence.address
    number    Confidence of the address
  result.confidence.driving_class
    number    Confidence of the type of driveable vehicle
  result.confidence.issuing_authority
    number    Confidence of the issuing authority
  result.confidence.birth_date
    number    Confidence of the birth date
  result.confidence.qualification_category_list.[N].category
    number    Qualification category. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.confidence.qualification_category_list.[N].initial_issue_date
    number    Initial issue date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.confidence.qualification_category_list.[N].issue_date
    number    Validity start date. This parameter is optional, depending on the layout of the transportation qualification certificate.
  result.confidence.qualification_category_list.[N].expiry_date
    number    Validity expiration date
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "Province recognized from the image",
    "assessment_date": "Assessment date recognized from the image",
    "birth_date": "1979/12/22",
    "certificate_number": "22038119xxxxxxxxxx",
    "confidence": {
      "address": 0.9565,
      "assessment_date": 0.9917,
      "birth_date": 0.9821,
      "certificate_number": 0.9957,
      "continuing_education_info": 0.9795,
      "driving_class": 0.5711,
      "file_number": 0.9873,
      "id_number": 0.9974,
      "integrity_assessment_info": 0.9983,
      "issuing_authority": 0.9234,
      "name": 0.9944,
      "nationality": 0.995,
      "phone_number": 0.8987,
      "qualification_category_list": [
        {
          "category": 0.9979,
          "expiry_date": 0.9988,
          "initial_issue_date": 0.9883,
          "issue_date": 0.9964
        }
      ],
      "registration_date": 0.9806,
      "sex": 0.9863,
      "union_card_number": 0.9973,
      "work_unit": 0.8285
    },
    "continuing_education_info": "Continuing education information recognized from the image",
    "driving_class": "A2",
    "file_number": "3704020030xxxxxxxxxxxxxxxxx",
    "id_number": "140xxxxxxxxxxxxxxx",
    "integrity_assessment_info": "Integrity assessment information recognized from the image",
    "issuing_authority": "Issuing authority recognized from the image",
    "name": "xxx",
    "nationality": "Nationality recognized from the image",
    "phone_number": "139xxxxxxxx",
    "qualification_category_list": [
      {
        "category": "Qualification category recognized from the image",
        "expiry_date": "Validity expiration date recognized from the image",
        "initial_issue_date": "Initial issuing date recognized from the image",
        "issue_date": "Validity start date recognized from the image"
      }
    ],
    "registration_date": "Registration date recognized from the image",
    "sex": "Gender recognized from the image",
    "union_card_number": "3105060xxxxxxxxxxxx",
    "work_unit": "Company recognized from the image"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
