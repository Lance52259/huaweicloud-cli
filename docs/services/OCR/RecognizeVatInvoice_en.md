# RecognizeVatInvoice

This API detects and extracts text from images ofVat Invoices and converts the text into a structured JSON format. Only images, PDFs, and OFDs can be recognized. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
Only the Vat Invoices in the People's Republic of China can be recognized.
The following Vat Invoices are supported: special Vat Invoice, common Vat Invoice, electronic common Vat Invoice, special electronic Vat Invoice, electronic common Vat Invoice (toll), and common Vat Invoice (roll invoice).
If there are multiple cards and tickets in one image, call Auto Classification.

- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/vat-invoice`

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
  --advanced_mode
    optional    boolean    body    The default value is false. If set to true, more fields will be returned.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image, PDF, or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only files in JPEG, JPG, PNG, BMP, TIFF, PDF or OFD format can be recognized. Only the first page of PDF files with multiple pages is recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --ofd_to_image_mode
    optional    boolean    body    Whether to convert OFD files to images. When the input file is an OFD, there are two processing schemes:
    Scheme 1: Directly parse the OFD file and extract structured information.
    Scheme 2: Convert it to images before performing recognition. This scheme is more robust but significantly increases latency.
    The options are:
    •	false: Choose scheme one.
    •	true: Choose scheme two.
    If not specified, false is used by default.
  --page_num
    optional    integer    body    Page number. The default value is 1, indicating that the result on the first page is returned. If the input value is not greater than the number of pages in the PDF, the corresponding page result will be returned.
  --return_text_location
    optional    boolean    body    Whether to return the location information of the recognized text block. The options are as follows:
    
    - true: Return to each text block area
    
    - false: Do not return individual text block regions
    
    If this parameter is not specified, the default value false is used.If the input parameter is not of the Boolean type, an invalid parameter error is reported.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, PDF, or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only files in JPEG, JPG, PNG, BMP, TIFF, PDF or OFD format can be recognized. Only the first page of PDF files with multiple pages is recognized.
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

Run `hcloud OCR RecognizeVatInvoice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeVatInvoice --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "advanced_mode": true,
    "image": "string",
    "ofd_to_image_mode": true,
    "page_num": 0,
    "return_text_location": true,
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
hcloud OCR RecognizeVatInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.title
    string    Title of a VAT invoice
  result.type
    string    VAT invoice type. The options are:
    - special: special VAT invoice
    
    - normal: general VAT invoice
    
    - electronic: electronic general VAT invoice (including the blockchain invoice)
    
    - special_electronic: electronic special VAT invoice
    
    - toll: electronic general VAT invoice (toll)
    
    - roll: general VAT invoice (roll invoice)
    
    - fully_digitalized_special_electronic: special fully-digitalized electronic invoice
    
    - fully_digitalized_normal_electronic: general fully-digitalized electronic invoice
  result.invoice_tag
    string    Tag in the upper left corner of a VAT invoice. 
    The options are toll, invoice issuance, refined oil, acquisition, motor vehicle, and passenger transportation service.
    This parameter is returned only when advanced_mode is set to true.
  result.sum_amount
    string    Subtotal amount. 
    This parameter is returned when a fully-digitalized electronic invoice is transferred.
  result.sum_tax
    string    Subtotal tax amount. 
    This parameter is returned when a fully-digitalized electronic invoice is transferred.
  result.serial_number
    string    Serial number of the invoice. 
    This parameter is returned only when advanced_mode is set to true.
  result.attribution
    string    Attribution of the invoice. 
    This parameter is returned only when advanced_mode is set to true.
  result.supervision_seal.[N]
    array<string>    Supervision seal of the invoice.
  result.code
    string    Invoice code
  result.print_code
    string    Machine-printed code.
    This parameter is returned only when advanced_mode is set to true.
  result.machine_number
    string    Machine number. 
    This parameter is returned only when advanced_mode is set to true.
  result.print_number
    string    For roll invoices, this number is the machine number. For common or VAT invoices, the number is in the upper right corner. For electronic or toll invoices, this field is not included.
    This parameter is returned only when advanced_mode is set to true.
  result.check_code
    string    Invoice verification code. 
    If the code is not included in this specific VAT invoice, an empty string is returned.
  result.number
    string    Invoice number
  result.issue_date
    string    Issue date
  result.encryption_block
    string    Password encryption block
  result.buyer_name
    string    Buyer's name
  result.buyer_id
    string    Buyer's taxpayer identifier
  result.buyer_address
    string    Buyer's address and mobile number
  result.buyer_bank
    string    Buyer's deposit bank and bank account
  result.seller_name
    string    Seller's name
  result.seller_id
    string    Seller's taxpayer identifier
  result.seller_address
    string    Seller's address and mobile number
  result.seller_bank
    string    Seller's deposit bank and bank account
  result.subtotal_amount
    string    Total amount
  result.subtotal_tax
    string    Total tax amount
  result.total
    string    Total price including tax
  result.total_in_words
    string    Tax-inclusive price in words. 
    This parameter is returned only when advanced_mode is set to true.
  result.remarks
    string    Remarks. 
    This parameter is returned only when advanced_mode is set to true.
  result.receiver
    string    Payee. 
    This parameter is returned only when advanced_mode is set to true.
  result.reviewer
    string    Reviewer. 
    This parameter is returned only when advanced_mode is set to true.
  result.issuer
    string    Issuer. 
    This parameter is returned only when advanced_mode is set to true.
  result.seller_seal.[N]
    array<string>    Seller's invoice seal.
  result.item_list.[N].name
    string    Name of goods or taxable labor services
  result.item_list.[N].specification
    string    Specifications
  result.item_list.[N].unit
    string    Unit
  result.item_list.[N].quantity
    string    Quantity
  result.item_list.[N].unit_price
    string    Unit price
  result.item_list.[N].license_plate_number
    string    License plate number
    When "advanced_mode" is set to "true," it is only returned when "type" is identified as "toll" or "invoice_tag" is identified as "toll fee.".
  result.item_list.[N].amount
    string    Amount
  result.item_list.[N].tax_rate
    string    Tax rate
  result.item_list.[N].tax
    string    Tax amount
  result.item_list.[N].end_date
    string    End date of the pass
    When "advanced_mode" is set to "true," it is only returned when "type" is identified as "toll" or "invoice_tag" is identified as "toll fee.".
  result.item_list.[N].start_date
    string    Start date of the pass
    When "advanced_mode" is set to "true," it is only returned when "type" is identified as "toll" or "invoice_tag" is identified as "toll fee.".
  result.item_list.[N].vehicle_type
    string    Vehicle type
    When "advanced_mode" is set to "true," it is only returned when "type" is identified as "toll" or "invoice_tag" is identified as "toll fee.".
  result.province
    string    Province
  result.city
    string    City
  result.total_pages
    string    Total pages
  result.current_page
    string    Current page
  result.confidence
    object    Confidence of each field. 
    This parameter is returned only when advanced_mode is set to true.
  result.text_location
    object    Position of a text box in the original image. Coordinates of the upper left, upper right, lower right, and lower left points are returned.
    This parameter is returned only when return_text_location is set to true.
  result.belong_buyer_name
    string    Buyer's name on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_seller_name
    string    Seller's name on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_vat_code
    string    Code of the VAT invoice.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_number
    string    Invoice number of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_pages
    string    Total number of pages of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_current_page
    string    Current page number of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_remarks
    string    Remarks on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_issue_date
    string    Date when the sales list is filled out.
    This parameter is returned when the transferred image contains a sales list.
  result.sales_mark
    boolean    Whether the image contains a sales list. The options are:
    - true: The input image contains a sales list.
    - false: The input image does not contain a sales list.
  result.belong_sum_amount
    string    Subtotal amount of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_sum_tax
    string    Subtotal tax amount of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_subtotal_amount
    string    Total amount or sum of the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_subtotal_tax
    string    Total tax amount on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_discount_amount
    string    Discount amount on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_discount_tax
    string    Discount tax amount on the sales list.
    This parameter is returned when the transferred image contains a sales list.
  result.belong_item_list.[N].name
    string    Name of goods or taxable labor services
  result.belong_item_list.[N].item_number
    string    Serial number
  result.belong_item_list.[N].specification
    string    Specifications
  result.belong_item_list.[N].unit
    string    Unit
  result.belong_item_list.[N].quantity
    string    Quantity
  result.belong_item_list.[N].unit_price
    string    Unit price
  result.belong_item_list.[N].amount
    string    Amount
  result.belong_item_list.[N].tax_rate
    string    Tax rate
  result.belong_item_list.[N].tax
    string    Tax amount
  result.passenger_travel_item_list.[N].traveler_name
    string    Traveler name.
  result.passenger_travel_item_list.[N].id_number
    string    Valid ID number.
  result.passenger_travel_item_list.[N].travel_date
    string    Travel date.
  result.passenger_travel_item_list.[N].departure_location
    string    Departure location.
  result.passenger_travel_item_list.[N].arrival_location
    string    Arrival location.
  result.passenger_travel_item_list.[N].class
    string    Class.
  result.passenger_travel_item_list.[N].transportation_type
    string    Transportation type.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "attribution": "Attribution recognized from the image",
    "buyer_address": "XXXX",
    "buyer_bank": "Buyer bank recognized from the image",
    "buyer_id": "917107277650880665",
    "buyer_name": "Buyer's name recognized from the image",
    "check_code": "",
    "city": "City recognized from the image",
    "code": "310316XXXX",
    "confidence": {
      "attribution": 0.996,
      "buyer_address": 0,
      "buyer_bank": "0. 0000",
      "buyer_id": 0.9869,
      "buyer_name": 0.9854,
      "check_code": 0.843,
      "city": 0.9936,
      "code": 0.99999,
      "encryption_block": 0.9922,
      "issue_date": 0.9848,
      "issuer": 0.9872,
      "item_list": [
        {
          "amount": 0.8227,
          "end_date": 0,
          "license_plate_number": 0,
          "name": 0.9779,
          "quantity": 0,
          "specification": 0,
          "start_date": 0,
          "tax": 0.8394,
          "tax_rate": 0.5183,
          "unit": 0,
          "unit_price": 0,
          "vehicle_type": 0
        }
      ],
      "machine_number": 0.907,
      "number": 1.9856,
      "print_number": 0,
      "province": 0.9936,
      "receiver": 0.985,
      "remarks": 0.8762,
      "reviewer": 0.9759,
      "seller_address": 0.9952,
      "seller_bank": 0.9829,
      "seller_id": 0.9914,
      "seller_name": 0.9883,
      "seller_seal": [
        0.9883,
        0.9914,
        0.9999
      ],
      "serial_number": 0.9652,
      "subtotal_amount": 0.9533,
      "subtotal_tax": 0.9167,
      "supervision_seal": [
        0.997,
        0.9945,
        0.996
      ],
      "title": 0.9962,
      "total": 0.9444,
      "total_in_words": 0.9854,
      "type": 0.996
    },
    "encryption_block": "6/+1+733\u003c672085+063\u003e82\u003e30\u003c1872/1\u003c\u003e*312671\u003c9\u003c1-11208-746599*6/\u003e+7\u003e2163+141-8737*4932+7970*11892126\u003e0*-+7+78\u003e1",
    "issue_date": "Date of issue recognized from the image",
    "issuer": "XX",
    "item_list": [
      {
        "amount": "8400.00",
        "end_date": "",
        "license_plate_number": "",
        "name": "Name recognized from the image",
        "quantity": "300",
        "specification": "Specification recognized from the image",
        "start_date": "",
        "tax": "1428.00",
        "tax_rate": "17%",
        "unit": "Unit recognized from the image",
        "unit_price": "28.00",
        "vehicle_type": ""
      }
    ],
    "machine_number": "310316XXXX",
    "number": "60543XXX",
    "print_number": "",
    "province": "Province recognized from the image",
    "receiver": "XX",
    "remarks": "Remarks recognized from the image",
    "reviewer": "XX",
    "seller_address": "XXXX",
    "seller_bank": "Seller bank recognized from the image",
    "seller_id": "9351099411892126",
    "seller_name": "Seller's name recognized from the image",
    "seller_seal": [
      "Seller seal recognized from the image",
      "91440300736259277E",
      "Seller seal recognized from the image"
    ],
    "serial_number": "Serial number recognized from the image",
    "subtotal_amount": "￥8850.00",
    "subtotal_tax": "￥1504.50",
    "supervision_seal": [
      "Supervision seal recognized from the image",
      "Supervision seal recognized from the image",
      "Supervision seal recognized from the image"
    ],
    "title": "Title recognized from the image",
    "total": "￥10354.50",
    "total_in_words": "Total amount in words recognized from the image",
    "type": "special"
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
