# RecognizePassport

Passport recognizes the text on the first page of a passport and returns the structured information in JSON format.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/passport`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. The OCR can split accounts for resources used by different user groups and users through the Enterprise Project Management (EPS).
    
    To obtain the value, go to the [Enterprise Project Management](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-2#/projects/list) page,Click the enterprise project name,Obtain the value of Enterprise-Project-Id on the enterprise project details page.
    
    For details about how to create an enterprise project, see the User Guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --country_code
    optional    string    body    Country code on the passport. The recognition mode is determined based on the country code.
    - If this parameter is left blank, OCR automatically matches the recognition mode based on the passport type identified by the service.
    - If you set this parameter to GENERAL, the passport is recognized based on the machine-readable code.
    - If this parameter is set to CHN, all fields in the Chinese passport are recognized.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network: HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE: 
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    - Ensure that the storage service where the images to be detected reside is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizePassport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizePassport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "country_code": "string",
    "image": "string",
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
hcloud OCR RecognizePassport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.passport_type
    string    Passport type. Possible values are as follows:
    
       P: ordinary passport
    
       W: diplomatic passport
    
       G: service passport
  result.country_code
    string    Country code.
  result.passport_number
    string    Passport ID.
  result.nationality
    string    Nationality of the passport holder.
  result.surname
    string    Last name.
  result.given_name
    string    Given game.
  result.sex
    string    Gender.
  result.date_of_birth
    string    Date of birth.
  result.date_of_expiry
    string    Passport date of expiry.
  result.date_of_issue
    string    Date of issue.
  result.place_of_birth
    string    Place of birth.
  result.place_of_issue
    string    Place of issue.
  result.issuing_authority
    string    Issuing authority
    The abbreviation of the issuing authority of each consulate is not unified. The abbreviation of Chinese issuing authority is P.R.China. For example, if the issuing authority is P.R.C, the recognition result is P.R.China.
  result.confidence
    object    Confidence information of a related field. The value ranges from 0 to 1.
    
    Confidence of related fields. A higher confidence indicates a more accurate result.
    
    The confidence is not equal to the accuracy, and is calculated through related algorithms.
  result.extra_info
    object    By default, this parameter is left blank. For a Chinese passport, extra_info contains Chinese character-described fields on the passport, such as the name and place of birth.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "confidence": {
      "country_code": 0.8949,
      "date_of_birth": 0.9998,
      "date_of_expiry": 0.9995,
      "date_of_issue": 0.9969,
      "given_name": 0.9729,
      "issuing_authority": 0.9985,
      "nationality": 0.9189,
      "passport_number": 0.9997,
      "passport_type": 0.9976,
      "place_of_birth": 0.836,
      "place_of_issue": 0.8859,
      "sex": 0.8175,
      "surname": 0.9729
    },
    "country_code": "CHN",
    "date_of_birth": "1990-12-12",
    "date_of_expiry": "2020-07-08",
    "date_of_issue": "2010-07-09",
    "extra_info": {
      "local_language": {
        "issuing_authority": "Issuing authority recognized from the image",
        "name": "Name recognized from the image",
        "nationality": "Nationality recognized from the image",
        "place_of_birth": "Place of birth recognized from the image",
        "place_of_issue": "Place of birth recognized from the image",
        "sex": "Gender recognized from the image"
      }
    },
    "given_name": "ZHAO",
    "issuing_authority": "MPS Exit \u0026 Entry Administration",
    "nationality": "CHINESE",
    "passport_number": "ED9996060",
    "passport_type": "P",
    "place_of_birth": "HUNAN",
    "place_of_issue": "GUANGDONG",
    "sex": "F",
    "surname": "HU"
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
