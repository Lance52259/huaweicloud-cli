# RecognizeBusinessLicense

This API detects and extracts text from the primary page of images of business licenses and converts the text into a structured JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/business-license`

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
    The Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, PDF, or TIFF format can be recognized. Only the first page of PDF files with multiple pages is recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, PDF, or TIFF format can be recognized. Only the first page of PDF files with multiple pages is recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

```bash
hcloud OCR RecognizeBusinessLicense --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.registration_number
    string    - Registration number of the old business license
    
    - Social security number of the three-in-one business license
  result.name
    string    Enterprise name
  result.type
    string    Company, enterprise, or entity type，or type.
  result.address
    string    Residence, business residence, or enterprise residence, or principal place of business, or business site.
  result.legal_representative
    string    Legal representative or principal, or executive Partner, or investor, or operators
  result.registered_capital
    string    Registered capital,or Date of Registration.
  result.organization_form
    string    Organization form
  result.found_date
    string    Date of establishment, Date of Registration
  result.business_term
    string    Business term
    > Note:
    - If there is no expiration date, it will be assumed that the business is open indefinitely.
  result.business_scope
    string    Business scope
  result.issue_date
    string    Date of issue
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "Address recognized from the image",
    "business_scope": "Business scope recognized from the image",
    "business_term": "Business term recognized from the image",
    "confidence": {
      "address": "0.9996",
      "business_scope": "0.9584",
      "business_term": "0.9636",
      "found_date": "0.9796",
      "issue_date": "0.9344",
      "legal_representative": "0.9256",
      "name": "0.9999",
      "organization_form": 0,
      "registered_capital": "0.9862",
      "registration_number": "0.9562",
      "type": "0.9631"
    },
    "found_date": "Establishment date recognized from the image",
    "issue_date": "Issue date recognized from the image",
    "legal_representative": "Legal representative or principal recognized from the image",
    "name": "Enterprise name recognized from the image",
    "organization_form": "",
    "registered_capital": "Registered capital recognized from the image",
    "registration_number": "1234567890A",
    "type": "Enterprise type recognized from the image"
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
