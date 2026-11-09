# RecognizeInvoiceVerification

This API verifies 10 types of Vat Invoices:
They include special Vat Invoices, general Vat Invoices, general Vat Invoices (roll), electronic special Vat Invoices, electronic general Vat Invoices, electronic general Vat Invoices (toll invoices), sales invoices for both new and used vehicles, electronic blockchain invoices, and fully-digitalized electronic invoices. This API then converts the information into a structured format.
For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/invoice-verification`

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
  --code
    required    string    body    Invoice code. Leave this parameter empty for a fully-digitalized electronic invoice.
  --issue_date
    required    string    body    Issue date, in YYYY-MM-DD format
  --number
    required    string    body    Invoice number
  --check_code
    optional    string    body    Last six digits of the verification code.
    - This parameter is mandatory for the following types of invoices:
      General VAT invoice, electronic general VAT invoice, general VAT invoice (roll form), electronic general VAT invoice (toll), and electronic blockchain invoice.
    
    - A five-digit verification code is required for an electronic blockchain invoice.
  --subtotal_amount
    optional    string    body    Total amount. The amount must match the valid digits on the invoice. For example, if the amount on the invoice is 88.00, the input string must be "88.00" to ensure successful verification. Inputting "88" or "88.0" may result in an error message of "result_code": "1010", "Parameter error."
    
    - The parameter cannot be empty for the following types of invoices:
    
      VAT special invoice, electronic special VAT invoice, unified invoice for motor vehicle sales, unified invoice for used vehicle sales, electronic blockchain invoice, and fully digitalized electronic invoice.
    
    - Enter the total invoice amount excluding tax for the following types of invoices:
    
      Special VAT invoice, electronic special VAT invoice, unified invoice for motor vehicle sales, and electronic blockchain invoice.
    
    - Enter the total price of the vehicle on the invoice.
    
      Used vehicle sales invoice.
    
    - Enter the total amount on the invoice.
    
      Fully-digitalized electronic invoice.
    
    - Fill in the fare or refund fee
    
      Fully-digitalized electronic invoice (railway e-ticket)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeInvoiceVerification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeInvoiceVerification --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "check_code": "string",
    "code": "string",
    "issue_date": "string",
    "number": "string",
    "subtotal_amount": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeInvoiceVerification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    object    Recognition result
    
    This parameter is not returned when the API fails to be called.
    The returned parameters vary according to the invoice type.
    - VAT invoice
      This type includes special VAT invoice, general VAT invoice, general VAT invoice (roll form), electronic special VAT invoice, electronic general VAT invoice, electronic general VAT invoice (toll), and electronic blockchain invoice.
    - Mvs invoice
    - Used vehicle sales invoice
    - Airline e-ticket itinerary
    - Railway e-ticket
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "buyer_address": "",
    "buyer_bank": "",
    "buyer_id": "914xxxx0192xxxxx00",
    "buyer_name": "Buyer's name recognized from the image",
    "check_code": "79803688040374606000",
    "code": "031001900204",
    "deductible_toll": "N",
    "issue_date": "20200809",
    "issuer": "",
    "items": [
      {
        "amount": "1400.00",
        "end_date": "",
        "license_plate_number": "",
        "name": "",
        "quantity": "1",
        "specification": "",
        "start_date": "",
        "tax": "***",
        "tax_rate": "Tax rate recognized from the image",
        "unit": "1",
        "unit_price": "1400.00",
        "vehicle_type": ""
      }
    ],
    "machine_number": "661814241000",
    "number": "12528000",
    "receiver": "",
    "remarks": "3091",
    "result_code": "1000",
    "result_message": "The invoice verification information is consistent with the tax authority’s information.",
    "reviewer": "",
    "seller_address": "Seller's address recognized from the image",
    "seller_bank": "Seller's opening bank recognized from the image",
    "seller_id": "913101177858977000",
    "seller_name": "Seller's name recognized from the image",
    "status": "valid",
    "subtotal_amount": "1400.00",
    "subtotal_tax": "0.00",
    "total": "1400.00",
    "total_in_words": "Total vehicle price in words recognized from the image",
    "type": "vat_normal"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0118",
  "error_msg": "Service request error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
