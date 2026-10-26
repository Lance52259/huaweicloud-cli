# RecognizeAutoClassification

This API detects and locates text from documents (tickets, certificates, or other text carriers) and converts the text into a structured JSON format.
The API returns the position coordinates of the documents, recognized structured information, and the corresponding category in a list.
> Note:
Only the documents that are successfully recognized are charged. For example, if an image contains three documents and two are successfully recognized while one fails, the service will only charge for the two successful recognitions.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/auto-classification`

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
  --detect_seal
    optional    boolean    body    If the input parameters of the specified document are incorrect, the document recognition fails, and the error "AIS.0101": "The input parameter is invalid." is reported.
    - true:  Enable the function of checking whether a document contains seals.
    
    - false: Disable the function of checking whether a document contains seals.
    > Note: 
    - Disable the function of checking whether a document contains seals.
  --extended_parameters
    optional    object    body    You can specify the input parameters of the document to be recognized. For details about the parameters, see their respective API in this document. If not set, an image is imported by default.
    The current version supports the following document types:
    - vat_invoice: VAT invoice (including fully-digitalized electronic invoice)
    
    - quota_invoice: quota invoice
    
    - taxi_invoice: taxi invoice
    
    - train_ticket: train ticket
    
    - flight_itinerary: flight itinerary
    
    - toll_invoice: toll invoice
    
    - mvs_invoice: motor vehicle sales invoice
    
    - id_card: ID card
    
    - passport: passport
    
    - driver_license: driver's license
    
    - vehicle_license: vehicle license
    
    - transportation_license: transportation license
    
    - bankcard: bank card
    
    - bus_ship_ticket: vehicle and ferry ticket
    
    - ride_hailing_itinerary: ride-hailing itinerary
    
    - machine_printed_invoice: general printed invoice
    > Note: 
    - If the input parameters of the specified document are incorrect, the document recognition fails, and the error "AIS.0101": "The input parameter is invalid." is reported.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image, PDF or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, PDF, or OFD format can be recognized.If the file format is OFD, only VAT invoices can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --pdf_page_number
    optional    integer    body    Specify which page of the PDF to recognize. If this parameter is specified, the content on the specified page is identified. If not specified, the default is to recognize the first page.
    
    > Note:
    
    - To recognize the content on a specific page of a PDF, pass the page number through this parameter. Currently, the extended_parameters parameter cannot be used to specify the page number of a receipt PDF.
  --type_list.[N]
    optional    array<string>    body    Ticket Type,The current version supports:
    - >-
      vat_invoice: VAT invoice
    - >-
      taxi_invoice: taxi invoice
    - >-
      vat_invoice_sales_list: VAT invoice (sales list)
    - >-
      flight_itinerary: flight itinerary
    - >-
      mvs_invoice: motor vehicle sales invoice
    - >-
      id_card_portrait_side: Front side of an ID card (with the profile)
    - >-
      driver_license_front: Primary page of a driving license
    - >-
      vehicle_license_front: Primary page of a vehicle license
    - >-
      transportation_license: Transportation license
    - >-
      quota_invoice: quota invoice
    - >-
      train_ticket: train ticket
    - >-
      toll_invoice: toll invoice
    - >-
      passport: passport
    - >-
      id_card_emblem_side: Back side of an ID card (with the national emblem)
    - >-
      driver_license_back: Secondary page of a driving license
    - >-
      vehicle_license_back: Secondary page of a vehicle license
    - >-
      bankcard: bank card
    - >-
      bus_ship_ticket: vehicle and ferry ticket
    - >-
      ride_hailing_itinerary: ride hailing itinerary
    - >-
      machine_printed_invoice: general printed invoice
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image, PDF or OFD file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, TIFF, PDF, or OFD format can be recognized.If the file format is OFD, only VAT invoices can be recognized.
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

Run `hcloud OCR RecognizeAutoClassification --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeAutoClassification --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_seal": true,
    "extended_parameters": "value",
    "image": "value",
    "pdf_page_number": 1,
    "type_list": [
      {}
    ],
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeAutoClassification --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].status.error_code
    string    Status code of documents
  result.[N].status.error_msg
    string    Status of each document
  result.[N].content
    object    Structured identification results of documents.To learn more about the response parameters for each document type, refer to their respective API in this document.
  result.[N].type
    string    Ticket type
  result.[N].location.[N].[N]
    array<integer>    Location of a text block
  result.[N].seal_mark
    boolean    Check whether the document contains seals. The options are:
    -  true: The document contains seals.
    -  false: The document does not contain seals.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "content": {
        "city": "xxx",
        "code": "133101982501",
        "confidence": {
          "city": 0.9999,
          "code": 0.9344,
          "currency": 0.9999,
          "departure_date": 0.9992,
          "departure_station": 0.9984,
          "departure_time": 0.964,
          "destination_station": 0.9232,
          "id_number": 0.9752,
          "name": 0.9024,
          "number": 0.9864,
          "province": 0.9999,
          "title": 0.322,
          "total_amount": 0.9992
        },
        "currency": "RMB",
        "departure_date": "xxxxx",
        "departure_station": "xxx",
        "departure_time": "20:00",
        "destination_station": "xxx",
        "id_number": "331021xxxxxx3018",
        "name": "xx",
        "number": "00462506",
        "province": "xxx",
        "title": "xxx",
        "total_amount": "9.00"
      },
      "location": [
        [
          10,
          11
        ],
        [
          607,
          9
        ],
        [
          608,
          244
        ],
        [
          9,
          247
        ]
      ],
      "seal_mark": true,
      "status": {
        "error_code": "AIS.0000",
        "error_msg": "Succeeded."
      },
      "type": "bus_ship_ticket"
    },
    {
      "content": {
        "date": "2020-06-28",
        "date_end": "2020-06-24",
        "date_start": "2020-06-19",
        "items_list": [
          {
            "amount": "166.90",
            "city": "xxx",
            "departure": "xxxx",
            "destination": "xxx",
            "dropoff_time": "",
            "mileage": "45",
            "pickup_time": "06-19 21:37 Friday",
            "provider": "",
            "remarks": "",
            "serial_number": "1",
            "time_order": "",
            "vehicle_type": "xx"
          },
          {
            "amount": "144.10",
            "city": "xx",
            "departure": "xxxx",
            "destination": "xxx",
            "dropoff_time": "",
            "mileage": "34.48",
            "pickup_time": "06-24 21:46 Wednesdays",
            "provider": "",
            "remarks": "",
            "serial_number": "2",
            "time_order": "",
            "vehicle_type": "xx"
          }
        ],
        "itineraries": "2",
        "phone_number": "17xxxx99344",
        "title": "xxx",
        "total": "351.40"
      },
      "location": [
        [
          70,
          330
        ],
        [
          560,
          330
        ],
        [
          559,
          558
        ],
        [
          70,
          557
        ]
      ],
      "seal_mark": true,
      "status": {
        "error_code": "AIS.0000",
        "error_msg": "Succeeded."
      },
      "type": "ride_hailing_itinerary"
    },
    {
      "content": {},
      "location": [
        [
          816,
          103
        ],
        [
          2125,
          103
        ],
        [
          2125,
          978
        ],
        [
          816,
          978
        ]
      ],
      "seal_mark": false,
      "status": {
        "error_code": "AIS.0104",
        "error_msg": "The image is not supported or the image quality is poor."
      },
      "type": "quota_invoice"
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
