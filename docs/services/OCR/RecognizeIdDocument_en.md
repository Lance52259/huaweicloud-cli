# RecognizeIdDocument

This API identifies and extracts text from images of identity documents issued by multiple countries and regions, such as ID cards, driving licenses, and passports, and converts the text into a structured format. Table 1 lists the mapping between the countries/regions and identity documents.

**Table 1 Mapping between countries/regions and identity documents**

| Country/Region    | English name       | Country/Region Code | Document Type                                               |
| ----------------- | ------------------ | ------------------- | ----------------------------------------------------------- |
| Vietnam           | Vietnam            | VNM                 | PP,  DL, ID                                                 |
| India             | India              | IND                 | PP                                                          |
| Philippines       | Philippines        | PHL                 | PP,  DL, ID (UUMID only)                                    |
| Albania           | Albania            | ALB                 | PP,  DL, and ID                                             |
| Brazil            | Brazil             | BRA                 | PP                                                          |
| Indonesia         | Indonesia          | IDN                 | PP                                                          |
| Malaysia          | Malaysia           | MYS                 | PP                                                          |
| Nigeria           | Nigeria            | NGA                 | PP                                                          |
| Pakistan          | Pakistan           | PAK                 | PP                                                          |
| Russia            | Russia             | RUS                 | PP  (Only the international standard version is supported.) |
| Taiwan (China)    | Taiwan  (China)    | TWN                 | PP                                                          |
| Ukraine           | Ukraine            | UKR                 | PP                                                          |
| Thailand          | Thailand           | THA                 | ID,PP                                                       |
| Chile             | Chile              | CHL                 | ID,PP                                                       |
| Hong Kong (China) | Hong  Kong (China) | HKG                 | ID                                                          |

- PP: passport
- DL: driving license
- ID: identification card,which is an identity card issued by a country or region, such as an ID card, voter registration card, and social security card.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/id-document`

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
  --country_region.[N]
    optional    array<string>    body    Code of the country or region where a certificate is issued. The name must comply with ISO 3166-1 alpha-2 codes. This parameter is optional.
    You can enter one or more country/region codes. After this parameter is specified, the service identifies cards only in the specified country or region. If this parameter is left blank, all supported cards are identified. It is recommended that this field be filled in when the country/region is fixed or limited. For the list of supported countries and regions, see Table 1 Mapping between countries/regions and identity documents.
  --id_type.[N]
    optional    array<string>    body    Certificate type. This parameter is optional. One or more types of documents are supported.
    If this parameter is specified, the service identifies only the documents of the specified type. If this parameter is left blank, all types of documents are identified by default. You are advised to configure this parameter if the document type is known. The following document types are supported:
    - PP: passport
    - DL: driving license
    - ID: identification card,which is an identity card issued by a country or region, such as an ID card, voter registration card, and social security card.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
  --return_portrait_image
    optional    boolean    body    Whether to return the portrait image (face image in the document).
    The value true indicates that the portrait image needs to be returned, and the value false indicates that the portrait image does not need to be returned.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Only images in JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - Public network HTTP/HTTPS URL
    - URL provided by OBS. You need to be authorized to use OBS data, including service authorization, temporary authorization, and anonymous public authorization. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > NOTE:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeIdDocument --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeIdDocument --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "country_region": [
      {}
    ],
    "id_type": [
      {}
    ],
    "image": "string",
    "return_portrait_image": true,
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
hcloud OCR RecognizeIdDocument --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.country_region
    string    Code of the country or region where a certificate is issued. The code must be defined in ISO 3166-1 alpha-2 codes. For the list of supported countries and regions, see Table 1.
  result.id_type
    string    Document type. Value options are as follows:
    - PP: passport
    - DL: driving license
    - ID: identification card,which is an identity card issued by a country or region, such as an ID card, voter registration card, and social security card.
  result.side
    string    Front or back of an identity document. Value options are as follows:
    - front: front side of the document, which is typically the side that contains a portrait.
    - back: front is returned if a document has only one side.
  result.first_name
    string    First name
  result.last_name
    string    Last name
  result.sex
    string    Gender. Value options are as follows:
    M:male
    F:female
    X:third gender
  result.nationality
    string    Nationality of the document holder
  result.birth_date
    string    Date of birth, in YYYY-MM-DD format
  result.issue_date
    string    Date of issue, in YYYY-MM-DD format
  result.expiry_date
    string    Expiration date, in YYYY-MM-DD format
  result.document_number
    string    Document number
  result.address
    string    Contact address of the holder
  result.issuing_authority
    string    Issuing authority
  result.portrait_image
    string    Base64 code of the head portrait on the document, which is optional
  result.confidence
    object    Field confidence. The value is a decimal number ranging from 0 to 1. A larger value indicates a more reliable recognition results.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "country_region": "ALB",
    "id_type": "pp",
    "side": "front"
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
