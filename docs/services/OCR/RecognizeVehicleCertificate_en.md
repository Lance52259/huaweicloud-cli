# RecognizeVehicleCertificate

This API detects and extracts text from images of vehicle qualification certificates and converts the text into a structured format.For details about the constraints on using this API, see [Constraints and Limitations](https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR](https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/vehicle-certificate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --return_text_location
    optional    boolean    body    Location of a text block. The options are:
    
    - true: All text blocks will be returned
    - false: Text blocks will not be returned.
    If this parameter is not specified, the system does not return the location of any text blocks by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeVehicleCertificate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeVehicleCertificate --skeleton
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
hcloud OCR RecognizeVehicleCertificate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.certificate_number
    string    Certification number
  result.issue_date
    string    Date of issue
  result.manufacture_name
    string    Name of a vehicle manufacturer
  result.vehicle_brand
    string    Vehicle brand
  result.vehicle_name
    string    Vehicle name
  result.vehicle_model
    string    Vehicle model
  result.vin
    string    VIN
  result.vehicle_color
    string    Vehicle color
  result.chassis_model
    string    Chassis model
  result.chassis_id
    string    Chassis ID
  result.chassis_certificate_number
    string    Chassis certificate number
  result.engine_model
    string    Engine model
  result.engine_number
    string    Engine number
  result.fuel_type
    string    Fuel type
  result.displacement
    string    Displacement
  result.power
    string    Power
  result.emission_standard
    string    Emission standard
  result.fuel_consumption
    string    Fuel consumption
  result.overall_dimension_length
    string    Length
  result.overall_dimension_width
    string    Width
  result.overall_dimension_height
    string    Height
  result.container_dimension_length
    string    Loading space length
  result.container_dimension_width
    string    Loading space width
  result.container_dimension_height
    string    Loading space height
  result.spring_quantity
    string    Number of leaf springs
  result.tire_quantity
    string    Number of tires
  result.tire_size
    string    Tire size
  result.front_wheel_track
    string    Front track
  result.rear_wheel_track
    string    Rear track
  result.wheelbase
    string    Wheelbase
  result.axle_load
    string    Axle load
  result.axle_quantity
    string    Number of axes
  result.steering_form
    string    Steering type
  result.total_weight
    string    Gross mass
  result.equipment_weight
    string    Unladen mass
  result.maximum_laden_mass
    string    Rated load mass
  result.mass_utilization_coefficient
    string    Load mass utilization coefficient
  result.traction_weight
    string    Traction mass
  result.maximum_load_mass
    string    Maximum authorized total mass of semitrailer saddle
  result.cab_passenger_capacity
    string    Number of passengers allowed in the cab
  result.passenger_capacity
    string    Rated passenger capacity
  result.max_design_speed
    string    Maximum designed vehicle speed
  result.manufacture_date
    string    Date when a vehicle is manufactured
  result.confidence
    object    Confidence of a field. The value ranges from 0 to 1. A higher confidence indicates a higher accuracy of the field identified.
    The confidence is calculated using algorithms and is not equal to the accuracy.
  result.text_location
    object    Position of all fields identified on the original image, including the two-dimensional coordinates (x,y) of the four vertices in all text areas. The image coordinate system is used. The coordinate origin is the upper left corner of the image, the X axis is horizontal, and the Y axis is vertical.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "axle_load": "xxx/830",
    "axle_quantity": "x",
    "cab_passenger_capacity": "x",
    "certificate_number": "WAS1xxxx2399503",
    "chassis_certificate_number": "x",
    "chassis_id": "x",
    "chassis_model": "x",
    "confidence": {
      "axle_load": 0.9978,
      "axle_quantity": 0.9982,
      "cab_passenger_capacity": 0,
      "certificate_number": 0.9856,
      "chassis_certificate_number": 0,
      "chassis_id": 0,
      "chassis_model": 0,
      "container_dimension_height": 0,
      "container_dimension_length": 0,
      "container_dimension_width": 0,
      "displacement": 0.9954,
      "emission_standard": 0.9864,
      "engine_model": 0.9745,
      "engine_number": 0.9384,
      "equipment_weight": 0.9975,
      "front_wheel_track": 0.9815,
      "fuel_consumption": 0.9952,
      "fuel_type": 0.9845,
      "issue_date": 0.9931,
      "manufacture_date": 0.9856,
      "manufacture_name": 0.9485,
      "mass_utilization_coefficient": 0,
      "max_design_speed": 0.9999,
      "maximum_laden_mass": 0,
      "maximum_load_mass": 0,
      "overall_dimension_height": 0.9982,
      "overall_dimension_length": 0.9995,
      "overall_dimension_width": 0.9996,
      "passenger_capacity": 0.9992,
      "power": 0.9861,
      "rear_wheel_track": 0.9951,
      "spring_quantity": 0,
      "steering_form": 0.9946,
      "tire_quantity": 0.9984,
      "tire_size": 0.9631,
      "total_weight": 0.9863,
      "traction_weight": 0,
      "vehicle_brand": 0.9612,
      "vehicle_color": 0.9645,
      "vehicle_model": 0.9741,
      "vehicle_name": 0.9562,
      "vin": 0.9963,
      "wheelbase": 0.9762
    },
    "container_dimension_height": "x",
    "container_dimension_length": "x",
    "container_dimension_width": "x",
    "displacement": "x197",
    "emission_standard": "GBXXXXX-XXXX",
    "engine_model": "9NR",
    "engine_number": "A2853xx",
    "equipment_weight": "xx40",
    "front_wheel_track": "xx27",
    "fuel_consumption": "xx",
    "fuel_type": "Fuel type recognized from the image",
    "issue_date": "Issue date recognized from the image",
    "manufacture_date": "Manufacturing date recognized from the image",
    "manufacture_name": "Manufacturer recognized from the image",
    "mass_utilization_coefficient": "x",
    "max_design_speed": "xxx",
    "maximum_laden_mass": "x",
    "maximum_load_mass": "x",
    "overall_dimension_height": "14xx",
    "overall_dimension_length": "xx35",
    "overall_dimension_width": "17xx",
    "passenger_capacity": "x",
    "power": "xx",
    "rear_wheel_track": "xx26",
    "spring_quantity": "xx",
    "steering_form": "Steering type recognized from the image",
    "tire_quantity": "x",
    "tire_size": "XXXXX.X",
    "total_weight": "xx70",
    "traction_weight": "x",
    "vehicle_brand": "Vehicle brand recognized from the image",
    "vehicle_color": "Vehicle color recognized from the image",
    "vehicle_model": "TV7xxxxx",
    "vehicle_name": "Vehicle name recognized from the image",
    "vin": "LFMAYxxxxxxx92063",
    "wheelbase": "27xx"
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
