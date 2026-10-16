# RecognizeFlightItinerary

This API detects and extracts text from images of flight itineraries and converts the text into a structured JSON format. For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/flight-itinerary`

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
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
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

```bash
hcloud OCR RecognizeFlightItinerary --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.serial_number
    string    Serial number
  result.passenger_name
    string    Passenger name
  result.id_number
    string    ID number
  result.endorsements_restrictions
    string    Remarks
  result.order_number
    string    Order number
  result.fare
    string    Ticket price
  result.caac_development_fund
    string    Civil aviation development fund
  result.fuel_surcharge
    string    Fuel surcharge
  result.other_taxes
    string    Other taxes
  result.total
    string    Total amount
  result.e_ticket_number
    string    Electronic ticket number
  result.check_code
    string    Verification code
  result.reference_information
    string    Reference information
  result.insurance
    string    Insurance premium
  result.agent_code
    string    Sales agent code
  result.issue_organization
    string    Organization of issue
  result.issue_date
    string    Date of issue
  result.tax
    string    VAT amount
  result.tax_rate
    string    VAT rate
  result.buyer_name
    string    Buyer's name
  result.buyer_id
    string    Buyer's taxpayer identifier
  result.number
    string    Invoice number
  result.international_flag
    string    Whether the flight itinerary is domestic or international
  result.issue_status
    string    Issuance status
  result.gp_number
    string    GP number
  result.itinerary_list.[N].departure_station
    string    Departure station
  result.itinerary_list.[N].destination_station
    string    Destination station
  result.itinerary_list.[N].carrier
    string    Carrier
  result.itinerary_list.[N].flight
    string    Flight number
  result.itinerary_list.[N].cabin_class
    string    Seat class
  result.itinerary_list.[N].date
    string    Date
  result.itinerary_list.[N].time
    string    Time
  result.itinerary_list.[N].fare_basis
    string    Ticket type
  result.itinerary_list.[N].effective_date
    string    Effective date of the ticket
  result.itinerary_list.[N].expiry_date
    string    Expiration date of the ticket
  result.itinerary_list.[N].baggage_allowance
    string    Free baggage
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1.
    A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
    > Note:
    - The related fields in the confidence level are the same as those in the return value.
    - The order of the iterative_list in the confidence is the same as the order of the iterative_list in the return value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "agent_code": "SHA777  08677265",
    "buyer_id": "",
    "buyer_name": "",
    "caac_development_fund": "CN 100.00",
    "check_code": "4122",
    "confidence": {
      "agent_code": 0.9913,
      "buyer_id": "0,",
      "buyer_name": "0,",
      "caac_development_fund": 0.993,
      "check_code": 0.9985,
      "e_ticket_number": 0.9631,
      "endorsements_restrictions": 0.998,
      "fare": 0.9882,
      "fuel_surcharge": 0.9968,
      "id_number": 0.9836,
      "insurance": 0.7749,
      "international_flag": "0,",
      "issue_date": 0.9936,
      "issue_organization": 0.7142,
      "issue_status": "0,",
      "itinerary_list": [
        {
          "baggage_allowance": 0.9897,
          "cabin_class": 0.8744,
          "carrier": 0.9677,
          "date": 0.9993,
          "departure_station": 0.9179,
          "destination_station": 0.9577,
          "effective_date": 0,
          "expiry_date": 0,
          "fare_basis": 0.4006,
          "flight": 0.9957,
          "time": 0.9978
        },
        {
          "baggage_allowance": 0.5265,
          "cabin_class": 0.4239,
          "carrier": 0.9763,
          "date": 0.76,
          "departure_station": 0.9351,
          "destination_station": 0.9844,
          "effective_date": 0,
          "expiry_date": 0,
          "fare_basis": 0.4353,
          "flight": 0.7453,
          "time": 0.7311
        }
      ],
      "number": "0,",
      "other_taxes": 0,
      "passenger_name": 0.9851,
      "reference_information": 0.8408,
      "serial_number": 0.9993,
      "tax": "0,",
      "tax_rate": "0,",
      "total": 0.9999
    },
    "e_ticket_number": "7318230329982",
    "endorsements_restrictions": "Endorsement restriction recognized from the image",
    "fare": "CNY 2340.00",
    "fuel_surcharge": "YQ EXEMPT",
    "gp_number": "",
    "id_number": "G35018300",
    "insurance": "XXX",
    "international_flag": "",
    "issue_date": "2017-12-27",
    "issue_organization": "Issue organization recognized from the image",
    "issue_status": "",
    "itinerary_list": [
      {
        "baggage_allowance": "Free baggage recognized from the image",
        "cabin_class": "B",
        "carrier": "Carrier recognized from the image",
        "date": "2017-12-27",
        "departure_station": "Departure station recognized from the image",
        "destination_station": "Destination station recognized from the image",
        "effective_date": "",
        "expiry_date": "",
        "fare_basis": "B",
        "flight": "MU5393",
        "time": "13:00"
      },
      {
        "baggage_allowance": "20K",
        "cabin_class": "B",
        "carrier": "Carrier recognized from the image",
        "date": "2017-12-29",
        "departure_station": "Departure station recognized from the image",
        "destination_station": "Destination station recognized from the image",
        "effective_date": "",
        "expiry_date": "",
        "fare_basis": "B",
        "flight": "MU5312",
        "time": "16:30"
      }
    ],
    "number": "",
    "other_taxes": "",
    "passenger_name": "WANG/FEI",
    "reference_information": "Reference information recognized from the image",
    "serial_number": "12741641220",
    "tax": "",
    "tax_rate": "",
    "total": "CNY 2440.00"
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
