# RecognizeRealEstateCertificate

This API detects and extracts text from images of real estate certificates and converts the text into a structured format.For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/real-estate-certificate`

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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    An example is /9j/4AAQSkZJRgABAg.... If the image data contains an unnecessary prefix, the error "The image format is not supported" is reported.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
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
hcloud OCR RecognizeRealEstateCertificate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.issuer
    string    Issuer
  result.issue_date
    string    Date of issue
  result.real_estate_certificate_no
    string    Real estate certificate No.
  result.mortgage_seals
    integer    Number of mortgage seals
  result.canceled_mortgage_seals
    integer    Number of canceled mortgage seals
  result.estate_location
    string    Property location
  result.total_floors
    string    Total number of floors
  result.floor
    string    Floor
  result.year_built
    string    Year of completion
  result.structure
    string    Structure
  result.area
    string    Building area
  result.revenue_stamps
    integer    Number of stamp duty certificates
  result.ownership_certificate_no
    string    Property ownership certificate number
  result.estate_holder
    string    Property owner
  result.obligee
    string    Obligee
  result.ownership
    string    Ownership
  result.property_unit_no
    string    Unit number of the real estate
  result.right_type
    string    Rights type
  result.right_nature
    string    Nature of rights
  result.usage
    string    Usage
  result.intended_usage
    string    Design and planning purposes
  result.confidence
    object    Confidence of each field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "area": "Building area recognized from the image",
    "canceled_mortgage_seals": 0,
    "confidence": {
      "area": 0.6588,
      "canceled_mortgage_seals": 0,
      "estate_holder": 0,
      "estate_location": 0.8145,
      "floor": 0,
      "intended_usage": 0,
      "issue_date": 0.9198,
      "issuer": 0.974,
      "mortgage_seals": 0,
      "obligee": 0.8879,
      "ownership": 0.2806,
      "ownership_certificate_no": 0.8931,
      "property_unit_no": 0,
      "real_estate_certificate_no": 0.9475,
      "revenue_stamps": 0,
      "right_nature": 0,
      "right_type": 0,
      "structure": 0,
      "total_floors": 0,
      "usage": 0,
      "year_built": 0
    },
    "estate_holder": "xx",
    "estate_location": "Real estate location recognized from the image",
    "floor": "x",
    "intended_usage": "x",
    "issue_date": "2019-06-2x",
    "issuer": "Issuer recognized from the image",
    "mortgage_seals": 0,
    "obligee": "Obligee recognized from the image",
    "ownership": "xx",
    "ownership_certificate_no": "Property ownership certificate number recognized from the image",
    "property_unit_no": "x",
    "real_estate_certificate_no": "xx2010161776",
    "revenue_stamps": 0,
    "right_nature": "x",
    "right_type": "x",
    "structure": "x",
    "total_floors": "x",
    "usage": "x",
    "year_built": "x"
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
