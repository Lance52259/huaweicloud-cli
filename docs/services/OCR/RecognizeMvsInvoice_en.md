# RecognizeMvsInvoice

This API detects and extracts text from images of motor and used vehicle sales invoices and converts the text into JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
For details about the constraints on using this API, see Constraints. For details about how to use this API, see Introduction to OCR.
Note:
This VAT invoice is for use in People's Republic of China only.
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/mvs-invoice`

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
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,000 pixels. Images in JPEG, JPG, PNG, BMP, PDF, and TIFF formats are supported. Only the first page of PDF files with multiple pages is recognized.
    
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_confidence
    optional    boolean    body    If set to True, the response body will contain the confidence object, which is the confidence of each field.
    If set to False or the key does not exist, the response body will not contain the confidence object.
  --return_text_location
    optional    boolean    body    If set to True, the response body will contain the text_location object, which is the four-vertex coordinates of the detection box of each field.
    If set to False or the key does not exist, the response body will not contain the text_location object.
  --type
    optional    string    body    If this field does not exist, the original motor vehicle sales invoice output parameters are returned by default.
    If this field exists but the value is not auto, new, or used, error "AIS.0101 Invalid input parameters" is reported.
    If the value of this parameter is auto, the invoice type is automatically identified and returned.
    If the value of this parameter is new, the original motor vehicle invoice is identified and returned, and error "AIS.0104 Poor image quality" is reported when the invoices are inconsistent.
    If the value of this parameter is used, the second-hand motor vehicle invoice is identified and returned, and error "AIS.0104 Poor image quality" is reported when the invoices are inconsistent.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,000 pixels. Images in JPEG, JPG, PNG, BMP, PDF, and TIFF formats are supported. Only the first page of PDF files with multiple pages is recognized.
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

Run `hcloud OCR RecognizeMvsInvoice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeMvsInvoice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_confidence": true,
    "return_text_location": true,
    "type": "string",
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
hcloud OCR RecognizeMvsInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.code
    string    Invoice code
  result.number
    string    Invoice number
  result.machine_printed_code
    string    Machine-printed code
  result.machine_printed_number
    string    Machine-printed number
  result.issue_date
    string    Issue date
  result.machine_number
    string    Machine number
  result.buyer_name
    string    Name of the used vehicle buyer (company/individual)
  result.buyer_organization_number
    string    ID number or the organization code of the buyer
  result.buyer_id
    string    ID of the used vehicle buyer (company code/ID number)
  result.buyer_address
    string    Address of the used vehicle buyer (company/individual).
    This parameter is returned only when type is set to auto or used.
  result.buyer_phone
    string    Phone number of the used vehicle buyer (company/individual).
    This parameter is returned only when type is set to auto or used.
  result.seller_name
    string    Name of the used vehicle seller (company/individual)
  result.seller_phone
    string    Mobile number of the used vehicle seller
  result.seller_id
    string    ID of the seller (company code/ID number)
  result.seller_account
    string    Seller's bank account
  result.seller_address
    string    Seller's address (company/individual)
  result.licence_plate_number
    string    License plate number of the used vehicle.
    This parameter is returned only when type is set to auto or used.
  result.registration_number
    string    Registration number of the used vehicle.
    This parameter is returned only when type is set to auto or used.
  result.dept_motor_vehicles
    string    Name of the vehicle management center where the used vehicle is transferred to.
    This parameter is returned only when type is set to auto or used.
  result.seller_bank
    string    Seller's opening bank
  result.vehicle_type
    string    Vehicle type
  result.brand_model
    string    Manufacturer and vehicle model
  result.manufacturing_location
    string    Place of production
  result.quality_certificate
    string    Certification number
  result.import_certificate
    string    Import certificate number
  result.inspection_number
    string    Commercial inspection number
  result.engine_number
    string    Engine number
  result.vehicle_identification_number
    string    VIN
  result.tonnage
    string    Tonnage
  result.seating_capacity
    string    Maximum number of passengers
  result.tax_authority
    string    Local tax authority
  result.tax_authority_code
    string    Code of the local tax authority
  result.tax_payment_receipt
    string    Tax payment voucher number
  result.tax_rate
    string    VAT rate
  result.tax
    string    VAT amount
  result.tax_exclusive_price
    string    Tax-excluded price
  result.total
    string    Total price and tax (in figures)
  result.total_chinese
    string    Total price and tax (in words)
  result.fiscal_code
    string    Tax code
  result.auction_org_name
    string    Name of the used vehicle auction company.
    This parameter is returned only when type is set to auto or used.
  result.auction_org_address
    string    Address of the used vehicle auction company.
    This parameter is returned only when type is set to auto or used.
  result.auction_org_id
    string    Taxpayer ID of the used vehicle auction company.
    This parameter is returned only when type is set to auto or used.
  result.auction_org_bank_account
    string    Bank name and account number of the used vehicle auction company.
    This parameter is returned only when type is set to auto or used.
  result.auction_org_phone
    string    Phone number of the used vehicle auction company.
    This parameter is returned only when type is set to auto or used.
  result.used_vehicle_market_name
    string    Name of the used vehicle market.
    This parameter is returned only when type is set to auto or used.
  result.used_vehicle_market_id
    string    Taxpayer ID of the used vehicle market.
    This parameter is returned only when type is set to auto or used.
  result.used_vehicle_market_address
    string    Address of the used vehicle market.
    This parameter is returned only when type is set to auto or used.
  result.used_vehicle_market_bank_account
    string    Bank name and account number of the used vehicle market.
    This parameter is returned only when type is set to auto or used.
  result.used_vehicle_market_phone
    string    Mobile number of the used vehicle market.
    This parameter is returned only when type is set to auto or used.
  result.reverse_issue
    boolean    Identification for reverse issuance of invoices for used vehicles. True indicates that the invoice is issued reversely, and False indicates that the invoice is not issued reversely.
    This parameter is returned only when type is set to auto or used.
  result.remark
    string    Remarks
  result.drawer_name
    string    Issuer
  result.type
    string    Enumerated values are returned when the input parameter includes "type". The range of values includes:
    - Uniform Invoice for Motor Vehicle Sales
    - Electronic Invoice (Uniform Invoice for Motor Vehicle Sales)
    - Uniform Invoice for Second-hand Vehicle Sales
    - Electronic Invoice (Uniform Invoice for Second-hand Vehicle Sales)
  result.text_location
    object    Detection box object, which is a field-box coordinate pair. For example, in code [x0, y0], [x1,y1], [x2,y2], and [x3,y3], the coordinates are upper left corner, upper right corner, lower right corner, and lower left corner, respectively. If the field cannot be found in the original image, an empty list is returned.
    Instructions:
    - When the input data format is PDF, the returned field coordinates are for reference only, indicating the relative positional relationships between fields. If the invoice type is an electronic invoice (Unified Invoice for Motor Vehicle Sales) or an electronic invoice (Unified Invoice for Second-hand Vehicle Sales), the coordinates of the fields tax_authority and tax_authority_code are uniformly set to the maximum bounding rectangle of these two fields.
  result.confidence
    object    Confidence of the field text, which a field-character confidence pair. For example, the code is 0.9999. The value is the confidence of each character in the field. The format is FP32, and four bits are reserved. If the field does not exist, 0.0 is returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "brand_model": "Manufacturer and vehicle model recognized from the image",
    "buyer_id": "XXX",
    "buyer_name": "Buyer name recognized from the image",
    "buyer_organization_number": "XXX",
    "code": "144031624150",
    "engine_number": "XXX",
    "fiscal_code": "",
    "import_certificate": "",
    "inspection_number": "",
    "issue_date": "2017-07-19",
    "machine_number": "49991450XXXX",
    "machine_printed_code": "144031624150",
    "machine_printed_number": "00446874",
    "manufacturing_location": "Manufacturing location recognized from the image",
    "number": "00446874",
    "quality_certificate": "XXX",
    "seating_capacity": "5",
    "seller_account": "XXX",
    "seller_address": "Seller address recognized from the image",
    "seller_bank": "Seller bank recognized from the image",
    "seller_id": "XXX",
    "seller_name": "Seller name recognized from the image",
    "seller_phone": "0755-XXX",
    "tax": "￥21475.21",
    "tax_authority": "Tax authority recognized from the image",
    "tax_authority_code": "144030614",
    "tax_exclusive_price": "￥126324.79",
    "tax_payment_receipt": "",
    "tax_rate": "17%",
    "tonnage": "",
    "total": "￥147800.00",
    "total_chinese": "Total price and tax in words recognized from the image",
    "vehicle_identification_number": "XXX",
    "vehicle_type": "Vehicle type recognized from the image"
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
