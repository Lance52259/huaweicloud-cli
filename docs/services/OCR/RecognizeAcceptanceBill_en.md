# RecognizeAcceptanceBill

This API detects and extracts text from images of acceptance bills and converts the text into a structured JSON format.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/acceptance-bill`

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
hcloud OCR RecognizeAcceptanceBill --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.issue_date
    string    Date of issue
  result.due_date
    string    Due date of the bill
  result.bill_status
    string    Bill status
  result.bill_number
    string    Bill number
  result.issuer_full_name
    string    Drawer's full name
  result.issuer_account
    string    Drawer's account
  result.issuer_bank_name
    string    Drawer's bank name
  result.issuer_bank_number
    string    Drawer's bank number
  result.payee_full_name
    string    Payee's full name
  result.payee_account
    string    Payee's account
  result.payee_bank_name
    string    Payee's bank name
  result.payee_bank_number
    string    Payee's bank number
  result.issuance_guarantor_name
    string    Name of drawer's guarantor
  result.issuance_guarantor_address
    string    Address of the drawer's guarantor
  result.issuance_guarantor_account
    string    Account of the drawer's guarantor
  result.issuance_guarantee_date
    string    Guaranteed date of issuance
  result.issuance_guarantor_bank_number
    string    Bank number of the drawer's guarantor
  result.issuance_guarantor_bank_name
    string    Bank name of the drawer's guarantor
  result.amount_in_words
    string    Bill amount in words
  result.amount_in_figures
    string    Bill amount in figures
  result.acceptor_full_name
    string    Acceptor's full name
  result.acceptor_account
    string    Acceptor's account
  result.acceptor_bank_number
    string    Acceptor's bank number
  result.acceptor_bank_name
    string    Acceptor's bank name
  result.contract_number
    string    Contract number
  result.assignability
    string    Whether the bill can be transferred
  result.issuer_commitment
    string    Drawer's commitment
  result.acceptor_commitment
    string    Acceptor's commitment
  result.acceptance_date
    string    Acceptance date
  result.acceptance_guarantor_name
    string    Name of the acceptance guarantor
  result.acceptance_guarantor_address
    string    Address of the acceptance guarantor
  result.acceptance_guarantor_account
    string    Account of the acceptance guarantor
  result.acceptance_guarantee_date
    string    Guaranteed date of acceptance
  result.acceptance_guarantor_bank_number
    string    Bank number of the acceptance guarantor
  result.acceptance_guarantor_bank_name
    string    Bank name of the acceptance guarantor
  result.issuer_rating_entity
    string    Drawer's rating entity
  result.issuer_credit_rating
    string    Drawer's credit rating
  result.issuer_rating_due_date
    string    Drawer's rating due date
  result.acceptor_rating_entity
    string    Acceptor's rating entity
  result.acceptor_credit_rating
    string    Acceptor's credit rating
  result.acceptor_rating_due_date
    string    Acceptor's rating due date
  result.bill_package_number
    string    Bill package number
  result.remarks
    string    Remarks
  result.confidence
    object    Confidence of each field
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "acceptance_date": "20xx-07-10",
    "acceptance_guarantee_date": "xx",
    "acceptance_guarantor_account": "xx",
    "acceptance_guarantor_address": "xx",
    "acceptance_guarantor_bank_name": "xx",
    "acceptance_guarantor_bank_number": "xx",
    "acceptance_guarantor_name": "xx",
    "acceptor_account": "xx",
    "acceptor_bank_name": "Acceptor's bank name recognized from the image",
    "acceptor_bank_number": "302121XXX",
    "acceptor_commitment": "Acceptor's commitment recognized from the image",
    "acceptor_credit_rating": "xx",
    "acceptor_full_name": "Acceptor's full name recognized from the image",
    "acceptor_rating_due_date": "xx",
    "acceptor_rating_entity": "xx",
    "amount_in_figures": "￥XXX",
    "amount_in_words": "Amount in words recognized from the image",
    "assignability": "Assignability recognized from the image",
    "bill_number": "130212XXX",
    "bill_package_number": "xx",
    "bill_status": "Awaiting endorsement signature",
    "confidence": {
      "acceptance_date": 1,
      "acceptance_guarantee_date": 0,
      "acceptance_guarantor_account": 0,
      "acceptance_guarantor_address": 0,
      "acceptance_guarantor_bank_name": 0,
      "acceptance_guarantor_bank_number": 0,
      "acceptance_guarantor_name": 0,
      "acceptor_account": 0,
      "acceptor_bank_name": 0.9997,
      "acceptor_bank_number": 0.9998,
      "acceptor_commitment": 1,
      "acceptor_credit_rating": 0,
      "acceptor_full_name": 0.9999,
      "acceptor_rating_due_date": 0,
      "acceptor_rating_entity": 0,
      "amount_in_figures": 0.9999,
      "amount_in_words": 0.9998,
      "assignability": 1,
      "bill_number": 1,
      "bill_package_number": 0,
      "bill_status": 0.9997,
      "contract_number": 0,
      "due_date": 0.9999,
      "issuance_guarantee_date": 0,
      "issuance_guarantor_account": 0,
      "issuance_guarantor_address": 0,
      "issuance_guarantor_bank_name": 0,
      "issuance_guarantor_bank_number": 0,
      "issuance_guarantor_name": 0,
      "issue_date": 0.9998,
      "issuer_account": 1,
      "issuer_bank_name": 0.9999,
      "issuer_bank_number": 0.999,
      "issuer_commitment": 0.9998,
      "issuer_credit_rating": 0,
      "issuer_full_name": 1,
      "issuer_rating_due_date": 0,
      "issuer_rating_entity": 0,
      "payee_account": 1,
      "payee_bank_name": 0.9999,
      "payee_bank_number": 0.9999,
      "payee_full_name": 1,
      "remarks": 0
    },
    "contract_number": "xx",
    "due_date": "20xx-01-10",
    "issuance_guarantee_date": "xx",
    "issuance_guarantor_account": "xx",
    "issuance_guarantor_address": "xx",
    "issuance_guarantor_bank_name": "xx",
    "issuance_guarantor_bank_number": "xx",
    "issuance_guarantor_name": "xx",
    "issue_date": "20xx-07-10",
    "issuer_account": "811180XXX",
    "issuer_bank_name": "Issuer's bank name recognized from the image",
    "issuer_bank_number": "302121XXX",
    "issuer_commitment": "Issuer's commitment recognized from the image",
    "issuer_credit_rating": "xx",
    "issuer_full_name": "Issuer's full name recognized from the image",
    "issuer_rating_due_date": "xx",
    "issuer_rating_entity": "xx",
    "payee_account": "793201XXX",
    "payee_bank_name": "Payee's bank name recognized from the image",
    "payee_bank_number": "303124XXX",
    "payee_full_name": "Payee's full name recognized from the image",
    "remarks": "xxx"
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
