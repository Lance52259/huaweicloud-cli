# RecognizeMainlandTravelPermit

Mainland Travel Permit for Hong Kong, Macao, and Taiwan Residents OCR detects and extracts text from images of mainland travel permits and converts the text into a structured format. This OCR service supports the following two types of mainland travel permits: mainland travel permit for Hong Kong and Macao residents and mainland travel permit for Taiwan residents.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/mainland-travel-permit`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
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
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait. Value options are as follows:
    - true: The Base64 code of the portrait on the travel permit will be returned.
    - false: The Base64 code of the portrait on the travel permit will not be returned.
    If this parameter is not specified, false is used by default. In this case, the Base64 code of the portrait on the travel permit will not be returned.
  --return_portrait_location
    optional    boolean    body    Whether to return the location of the portrait on the travel permit. Value options are as follows:
    - true: The location of the portrait on the travel permit will be returned.
    - false: The location of the portrait on the travel permit will not be returned.
    If this parameter is not specified, false is used by default. In this case, the location of the portrait on the travel permit will not be returned.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network HTTP/HTTPS URL.
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeMainlandTravelPermit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeMainlandTravelPermit --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "image": "string",
    "return_portrait_image": true,
    "return_portrait_location": true,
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
hcloud OCR RecognizeMainlandTravelPermit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name
    string    Name in Chinese
  result.name_en
    string    Name in English
  result.birth_date
    string    Date of birth
  result.sex
    string    Gender
  result.valid_period
    string    Date of expiry
  result.issuing_authority
    string    Issuing authority
  result.number
    string    Permit number
  result.issue_place
    string    Place where the permit is issued
  result.issue_times
    string    Number of issuing times
  result.id_name
    string    ID card name on the back side of the permit
  result.id_number
    string    ID card number on the back side of the permit
  result.machine_code1
    string    Machine-readable code in the first line
  result.machine_code2
    string    Machine-readable code in the second line
  result.machine_code3
    string    Machine-readable code in the third line
  result.type
    string    Permit type. Value options are as follows:
    - Mainland Travel Permit for Hong Kong and Macao Residents
    - Mainland Travel Permit for Taiwan Residents
  result.side
    string    Whether the front or back side of the permit is displayed. Value options are as follows:
    - front: front side
    - back: back side
  result.portrait_image
    string    Base64 code of the portrait. This parameter is available only when return_portrait_image is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Location of the portrait on the original image
  result.confidence.name
    number    Confidence of Name
  result.confidence.name_en
    number    Confidence of English Name
  result.confidence.birth_date
    number    Confidence of Birth Date
  result.confidence.sex
    number    Confidence of Sex
  result.confidence.valid_period
    number    Confidence of validity period
  result.confidence.issuing_authority
    number    Confidence of issuing authority
  result.confidence.number
    number    Confidence of number
  result.confidence.issue_place
    number    Confidence of Place of Issue
  result.confidence.issue_times
    number    Confidence of Issue Times
  result.confidence.type
    number    Confidence of Type
  result.confidence.side
    number    Confidence of Side
  result.confidence.id_name
    number    Confidence of the ID name on the back of the permit
  result.confidence.id_number
    number    Confidence of the ID number on the back of the permit
  result.confidence.machine_code1
    number    Confidence of first line of machine-readable code
  result.confidence.machine_code2
    number    Confidence of second line of machine-readable code
  result.confidence.machine_code3
    number    Confidence of the third line of machine-readable code
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "birth_date": "1992.10.11",
    "confidence": {
      "birth_date": 0.9984,
      "issue_times": 0.9997,
      "issuing_authority": 0.9998,
      "name": 0.9999,
      "name_en": 0.9868,
      "number": 0.9999,
      "sex": 0.9999,
      "side": 1,
      "type": 0.9999,
      "valid_period": 0.9988
    },
    "issue_times": "00",
    "issuing_authority": "Bureau of Exit and Entry Administration of the Ministry of Public Security",
    "name": "Zhang San",
    "name_en": "ZHANG, SAN",
    "number": "E23xxxxxx",
    "sex": "M",
    "side": "front",
    "type": "Mainland Travel Permit for Hong Kong and Macao Residents",
    "valid_period": "1992.10.11-2002.04.04"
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
