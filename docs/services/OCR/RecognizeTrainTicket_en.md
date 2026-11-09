# RecognizeTrainTicket

This API detects and extracts text from images of train tickets and converts the text into a structured JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).

Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/train-ticket`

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
    The Base64 encoding of a single image, or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, or OFD format can be recognized. If the file format is OFD, only Railway e-ticket can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_text_location
    optional    boolean    body    Location of a text block. The options are:
    
    - true: All text blocks will be returned.
    
    - false: Text blocks will not be returned.
    
    If this parameter is not specified, the system does not return the location of any text blocks by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, or OFD format can be recognized. If the file format is OFD, only Railway e-ticket can be recognized.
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

Run `hcloud OCR RecognizeTrainTicket --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeTrainTicket --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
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
hcloud OCR RecognizeTrainTicket --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.ticket_id
    string    Ticket ID in the upper left corner of a train ticket
  result.check_port
    string    Ticket gate
  result.train_number
    string    Train number
  result.departure_station
    string    Departure station
  result.destination_station
    string    Destination station
  result.departure_station_en
    string    Departure station, in Pinyin
  result.destination_station_en
    string    Destination station, in Pinyin
  result.departure_time
    string    Departure time
  result.seat_number
    string    Seat number
  result.ticket_price
    string    Ticket price. For refund vouchers, it indicates the refund fee.
  result.sale_method
    string    Ticket selling method
  result.seat_category
    string    Seat class
  result.ticket_changing
    string    Identifier information, including initial ticket changes, refunds, and differential refunds.
  result.id_number
    string    ID number of the ticket holder
  result.name
    string    Name of the ticket holder
  result.log_id
    string    Ticket-selling code at the bottom of the ticket
  result.sale_location
    string    Ticket purchase venue
  result.invoice_style
    string    Type The options are:
    - paper: Paper train ticket
    - electronic: Railway e-ticket
    - refund_old: Refund voucher for reimbursement
    - refund_new: Paper train ticket refund voucher
    - refund_electronic: Railway e-ticket refund voucher
  result.issue_date
    string    Issue date
  result.discount_mark
    string    Discount mark
  result.serial_number
    string    Electronic ticket number
  result.tax_amount
    string    Tax amount
  result.tax_rate
    string    Tax rate
  result.air_conditioning
    string    Whether the train carriage provides air conditioning service
  result.original_invoice_number
    string    Original invoice number
  result.unified_social_credit_code
    string    Unified social credit code
  result.buyer_name
    string    Buyer's name
  result.total_amount_excluding_tax
    string    Tax-excluded price
  result.invoice_number
    string    Invoice number
  result.seal_mark
    boolean    Whether there is a stamp on the ticket. True indicates that there is a seal, and False indicates that there is no seal. The default value is False.
  result.title
    string    Title
  result.area
    string    Area
  result.receipt_number
    string    Receipt number
  result.amount_in_figures
    string    Bill amount in figures
  result.amount_in_words
    string    Bill amount in words
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
  result.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
    > Note: When the input data format is OFD, the returned field coordinates are an empty list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "air_conditioning": "",
    "amount_in_figures": "",
    "amount_in_words": "",
    "area": "",
    "buyer_name": "",
    "check_port": "B6",
    "confidence": {
      "air_conditioning": 0,
      "amount_in_figures": 0,
      "amount_in_words": 0,
      "area": 0,
      "buyer_name": 0,
      "check_port": 0.9165,
      "destination_station": 0.9998,
      "destination_station_en": 0.9848,
      "discount_mark": 0,
      "id_number": 0.9986,
      "invoice_number": 0,
      "issue_date": 0,
      "log_id": 0.9968,
      "name": 0.996,
      "original_invoice_number": 0,
      "receipt_number": 0,
      "sale_method": 0.9836,
      "seal_mark": false,
      "seat_category": 0.9958,
      "seat_number": 0.9985,
      "serial_number": 0,
      "starting_station": 0.9982,
      "starting_station_en": 0.9254,
      "starting_time": 0.5141,
      "tax_amount": 0,
      "tax_rate": 0,
      "ticket_changing": 0.9,
      "ticket_id": 0.9992,
      "ticket_office": 0.9984,
      "ticket_rates": 0.9977,
      "title": 0,
      "total_amount_excluding_tax": 0,
      "train_number": 0.9968,
      "unified_social_credit_code": 0
    },
    "departure_station": "Departure station recognized from the image",
    "departure_station_en": "Changshanan",
    "departure_time": "Departure time recognized from the image",
    "destination_station": "Destination station recognized from the image",
    "destination_station_en": "Wuhan",
    "discount_mark": "",
    "id_number": "1402271998****0012",
    "invoice_number": "",
    "invoice_style": "paper",
    "issue_date": "",
    "log_id": "65818301991213K090841",
    "name": "xxx",
    "original_invoice_number": "",
    "receipt_number": "",
    "sale_location": "Sales location recognized from the image",
    "sale_method": "Sales method recognized from the image",
    "seal_mark": false,
    "seat_category": "Seat class recognized from the image",
    "seat_number": "Seat number recognized from the image",
    "serial_number": "",
    "tax_amount": "",
    "tax_rate": "",
    "ticket_changing": "No",
    "ticket_id": "K090841",
    "ticket_price": "Ticket price recognized from the image",
    "title": "",
    "total_amount_excluding_tax": "",
    "train_number": "G1138",
    "unified_social_credit_code": ""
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
