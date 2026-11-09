# RecognizeTaxiInvoice

This API detects and extracts text from images of taxi invoices and converts the text into a structured JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/taxi-invoice`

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
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_text_location
    optional    boolean    body    Location of a text block. The options are:
    - true: All text blocks will be returned.
    - false: Text blocks will not be returned.
    If this parameter is not specified, the system does not return the location of any text blocks by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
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

Run `hcloud OCR RecognizeTaxiInvoice --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeTaxiInvoice --skeleton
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
hcloud OCR RecognizeTaxiInvoice --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.location
    string    Attribution
  result.code
    string    Invoice code
  result.number
    string    Invoice number
  result.phone_number
    string    Mobile numbers, including the numbers for the service company and the supervisory agency.
  result.company
    string    Organization
  result.taxi_number
    string    License plate number
  result.certificate_number
    string    Certificate number
  result.identification_number
    string    Identification number
  result.date
    string    Issue date
  result.boarding_time
    string    Pickup time
  result.alighting_time
    string    Drop-off time
  result.time
    string    Time, including the start time, end time, pickup time, and drop-off time
  result.unit_price
    string    Unit price
  result.distance
    string    Total distance
  result.waiting_time
    string    Waiting time
  result.fare
    string    Amount
  result.fuel_oil_surcharge
    string    Fuel surcharge
  result.call_service_surcharge
    string    Call service fee (reservation fee)
  result.total
    string    Received amount
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
  result.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "alighting_time": "12:15",
    "boarding_time": "12:03",
    "call_service_surcharge": "Call service fee  recognized from the image",
    "certificate_number": "318809",
    "code": "131001862215",
    "company": "",
    "confidence": {
      "alighting_time": 0.9798,
      "boarding_time": 0.9847,
      "call_service_surcharge": 0.7843,
      "certificate_number": 0.9411,
      "code": 0.9998,
      "company": 0,
      "date": 0.9665,
      "distance": 0.9731,
      "fare": 0.9896,
      "fuel_oil_surcharge": 0.8433,
      "identification_number": 0,
      "location": 0.9977,
      "number": 0.9976,
      "phone_number": 0.859,
      "taxi_number": 0.9607,
      "time": 0.9798,
      "total": 0.9896,
      "unit_price": 0.9174,
      "waiting_time": 0.9936
    },
    "date": "2019-03-15",
    "distance": "7.8",
    "fare": "Amount recognized from the image",
    "fuel_oil_surcharge": "Fuel surcharge recognized from the image",
    "identification_number": "",
    "location": "Location recognized from the image",
    "number": "03965809",
    "phone_number": "6416292",
    "taxi_number": "G.U4082",
    "time": "12:03-12:15",
    "total": "Received amount recognized from the image",
    "unit_price": "Unit price recognized from the image",
    "waiting_time": "00:02.09"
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
