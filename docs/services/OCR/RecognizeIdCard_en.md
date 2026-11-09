# RecognizeIdCard

This API detects and extracts text from ID card images and converts the text into an editable format. For details about the restrictions on using this API, see [Constraints and Limitations] (https://support.huaweicloud.com/intl/en-us/productdesc-ocr/ocr_01_0006.html). For details about how to use this API, see [Introduction to OCR] (https://support.huaweicloud.com/intl/en-us/qs-ocr/ocr_05_0001.html).
Note:
ID Card supports the recognition of Chinese residents' ID cards.
If there are multiple cards, certificates, and receipts in one image, call Auto Classification OCR .


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/id-card`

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
  --detect_blocking_within_border
    optional    boolean    body    Whether to enable the function to generate an alarm when detecting the ID card is blocked within its borders. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_blur
    optional    boolean    body    Whether to generate an alarm when detecting blurry ID card image. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_border_integrity
    optional    boolean    body    Whether to generate an alarm when detecting that ID card borders are incomplete. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_copy
    optional    boolean    body    Whether to detect if the ID card image is a black-and-white copy. The default value is false. The options are:
    - true: Return whether the ID card image is a copy.
    - false: Do not return whether the ID card image is a copy.
  --detect_glare
    optional    boolean    body    Whether to generate an alarm when detecting that the ID card is glaring. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_interim
    optional    boolean    body    Whether to generate an alarm when detecting that the ID card is a temporary one. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --detect_reproduce
    optional    boolean    body    Whether to detect if the ID card image has been recaptured. The default value is false. The options are:
    - true: Return whether the ID card image is recaptured.
    - false: Do not return whether the ID card image has been recaptured.
  --detect_tampering
    optional    boolean    body    Whether to generate an alarm when detecting that the ID card image has been edited using Photoshop. The default value is false. The options are:
    - true: Enable the alarm function.
    - false: Disable the alarm function.
  --image
    optional    string    body    Set either this parameter or url.
    The Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Images only in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Base64-encoded string of the image file. [View](https://support.huaweicloud.com/intl/en-us/ocr_faq/ocr_01_0032.html) the obtaining method.
  --return_adjusted_image
    optional    boolean    body    Whether to return the ID card face (Base64 code). The default value is false. The options are as follows:
    - true: Enable the ID card face (Base64 code) function.
    - false: Disable the ID card face (base64 code) function.
  --return_portrait_image
    optional    boolean    body    Indicates whether to return the avatar image information (Base64 code). The default value is false. The options are as follows:
    - true: Enable the avatar image information (Base64 code) function.
    - false: Disable the avatar image information (base64 code) function.
  --return_portrait_location
    optional    boolean    body    Whether to return the profile location. The default value is false. The options are:
    - true: Enable the function to return the profile location.
    - false: Disable the function to return the profile location.
  --return_text_location
    optional    boolean    body    Location of a text block. The options are:
    - true: The locations of all text blocks will be returned.
    - false: The locations of all text blocks will not be returned.
    If this parameter is not specified, the system does not return the text block location by default. If a non-Boolean value is entered, an error message will be displayed, indicating that the parameter is invalid.
  --return_verification
    optional    boolean    body    Whether to verify information such as the ID number. The default value is false. The options are:
    - true: The verification information is returned.
    - false: The verification information is not returned.
  --side
    optional    string    body    - front: the front of the ID card, with the profile
    - back: the back of the ID card, with the national emblem
    - double_side: information on both sides of the ID card
    > Note: If this parameter is left blank or unavailable, the system automatically detects the side of the ID card image. You are advised to set this parameter for higher recognition accuracy.
  --url
    optional    string    body    Set either this parameter or image.
    For URLs, the Base64 encoding of a single image must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 8,192 pixels. Images only in JPEG, JPG, PNG, BMP, or TIFF format can be recognized.
    Image URL. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeIdCard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeIdCard --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detect_blocking_within_border": true,
    "detect_blur": true,
    "detect_border_integrity": true,
    "detect_copy": true,
    "detect_glare": true,
    "detect_interim": true,
    "detect_reproduce": true,
    "detect_tampering": true,
    "image": "string",
    "return_adjusted_image": true,
    "return_portrait_image": true,
    "return_portrait_location": true,
    "return_text_location": true,
    "return_verification": true,
    "side": "string",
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
hcloud OCR RecognizeIdCard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.name
    string    Name.
  result.sex
    string    Gender.
  result.birth
    string    Date of birth.
  result.ethnicity
    string    Ethnicity.
  result.address
    string    Address.
  result.number
    string    ID number.
  result.issue
    string    Issuing authority.
  result.valid_from
    string    Date of issue.
  result.valid_to
    string    Date of expiry.
    > Note:
    - ID Card OCR supports the recognition of Chinese residents' ID cards.
  result.verification_result.valid_number
    boolean    ID number rule verification status
    - true: The ID number rule verification is successful.
    - false: The ID number rule verification fails.
    If the recognition result is a single-sided result and the ID card image is the national emblem side, the default value is false. If the input parameter side is set to double_side, the parameter exists only in the front dictionary.
    This parameter is returned only when return_verification is set to true.
  result.verification_result.valid_birth
    boolean    Whether the date of birth matches the ID number.
    - true: The date of birth matches the ID number.
    - false: The date of birth does not match the ID number.
    If the recognition result is a single-sided result and the ID card image is the national emblem side or the ID number rule verification fails, the default value is false. If the input parameter side is set to double_side, the dictionary exists only in the front parameter.
    This parameter is returned only when return_verification is set to true.
  result.verification_result.valid_sex
    boolean    Whether the gender matches the ID.
    - true: The gender matches the ID number.
    - false: The gender does not match the ID number.
    If the recognition result is a single-sided result and the ID card image is the national emblem side or the ID number rule verification fails, the default value is false. If the input parameter side is set to double_side, the dictionary exists only in the front parameter.
    This parameter is returned only when return_verification is set to true.
  result.verification_result.valid_date
    boolean    Whether the current date is within the validity period.
    - true: The current date is within the validity period.
    - false: The current date is not within the validity period.
    If the recognition result is a single-sided result and the ID card image is the profile side, the default value is false. If the input parameter side is set to double_side, this parameter exists only in the back directory.
    This parameter is returned only when return_verification is set to true.
  result.verification_result.valid_validity_period
    boolean    Whether the validity period of the ID card is valid.
    - true: The validity period of the ID card is valid.
    - false: The validity period of the ID card is invalid.
    If the recognition result is a single-sided result and the ID card image is the profile side, the default value is false. If the input parameter side is set to double_side, this parameter exists only in the back directory.
    This parameter is returned only when return_verification is set to true.
  result.text_location
    object    Position of the text box on the original image. It returns the coordinates of the four points: top-left, top-right, bottom-right, and bottom-left.
    These coordinates are returned only when return_text_location is set to true.
  result.portrait_image
    string    Base64 code of the ID card avatar.
    > Note:
    - This field is returned only when the return_portrait_image input parameter is set to true.
    - An empty string is returned when the input is the back of an ID card.
  result.adjusted_image
    string    Base64 code of the ID card image.
    > Note:
    - This field is returned only when the return_adjusted_image input parameter is set to true.
  result.portrait_location.[N].[N]
    array<integer>    Position of the profile on the original image
  result.detect_reproduce_result
    boolean    Whether the ID card is recaptured.
    - true: The ID card is recaptured.
    - false: The ID card is not recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.detect_copy_result
    boolean    Whether the ID card in the image is a black-and-white copy of the original ID card.
    - true: The ID card in the image is a copy.
    - false: The ID card in the image is the original.
    This parameter is returned only when detect_copy is set to true.
  result.detect_tampering_result
    boolean    Whether the ID card image has been edited using Photoshop.
    - true: The image has been edited.
    - false: The image has not been edited.
    This parameter is returned only when detect_tampering is set to true.
  result.detect_border_integrity_result
    boolean    Whether ID card borders are complete.
    - true: The borders are incomplete.
    - false: The borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.detect_blocking_within_border_result
    boolean    Whether the ID card is blocked within its borders.
    - true: The ID card is blocked within its borders.
    - false: The ID card is not blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
  result.detect_blur_result
    boolean    Whether the ID card image is blurry.
    - true: The ID card image is blurry.
    - false: The image is clear.
    This parameter is returned only when detect_blur is set to true.
  result.detect_interim_result
    boolean    Whether the ID card is a temporary one.
    - true: The ID card is a temporary one.
    - false: The ID card is not a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.detect_glare_result
    boolean    Whether the ID card is glaring.
    - true: The ID card is glaring.
    - false: The ID card is not glaring.
    This parameter is returned only when detect_glare is set to true.
  result.score_info.tampering_score
    integer    Alarm score for whether the ID card image has been edited using Photoshop. The higher the score, the more likely it is that the image has been edited using Photoshop.
    This parameter is returned only when detect_tampering is set to true.
  result.score_info.interim_score
    integer    Alarm score for whether the ID card is a temporary one. The higher the score, the more likely it is that the ID card is a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.score_info.reproduce_score
    integer    Alarm score for whether the ID card in the image is recaptured. The higher the score, the more likely it is that the ID card is recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.score_info.copy_score
    integer    Alarm score for whether the ID card in the image is a copy of the original one. The higher the score, the more likely it is that the ID card is a copy.
    This parameter is returned only when detect_copy is set to true.
  result.score_info.border_integrity_score
    integer    Alarm score for whether ID card borders are complete. The higher the score, the more likely it is that the ID card borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.score_info.blur_score
    integer    Alarm score for whether the ID card image is blurry. The higher the score, the more likely it is that the ID card image is blurry.
    This parameter is returned only when detect_blur is set to true.
  result.score_info.glare_score
    integer    Alarm score for whether the ID card is glaring. The higher the score, the more likely it is that the ID card is glaring.
    This parameter is returned only when detect_glare is set to true.
  result.score_info.blocking_within_border_score
    integer    Alarm score for whether the ID card is blocked within its borders. The higher the score, the more likely it is that the ID card is blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
  result.front.name
    string    Name.
  result.front.sex
    string    Gender.
  result.front.birth
    string    Date of birth.
  result.front.ethnicity
    string    Ethnicity.
  result.front.address
    string    Address.
  result.front.number
    string    ID number.
  result.front.portrait_image
    string    Base64 code of the ID card avatar.
    > Note:
    - This field is returned only when the return_portrait_image input parameter is set to true.
    - An empty string is returned when the input is the back of an ID card.
  result.front.adjusted_image
    string    Base64 code of the ID card image.
    > Note:
    - This field is returned only when the return_adjusted_image input parameter is set to true.
  result.front.verification_result.valid_number
    boolean    ID number rule verification status
    - true: The ID number rule verification is successful.
    - false: The ID number rule verification fails.
    If the recognition result is a single-sided result and the ID card image is the national emblem side, the default value is false. If the input parameter side is set to double_side, the parameter exists only in the front dictionary.
    This parameter is returned only when return_verification is set to true.
  result.front.verification_result.valid_birth
    boolean    Whether the date of birth matches the ID number.
    - true: The date of birth matches the ID number.
    - false: The date of birth does not match the ID number.
    If the recognition result is a single-sided result and the ID card image is the national emblem side or the ID number rule verification fails, the default value is false. If the input parameter side is set to double_side, the dictionary exists only in the front parameter.
    This parameter is returned only when return_verification is set to true.
  result.front.verification_result.valid_sex
    boolean    Whether the gender matches the ID.
    - true: The gender matches the ID number.
    - false: The gender does not match the ID number.
    If the recognition result is a single-sided result and the ID card image is the national emblem side or the ID number rule verification fails, the default value is false. If the input parameter side is set to double_side, the dictionary exists only in the front parameter.
    This parameter is returned only when return_verification is set to true.
  result.front.text_location
    object    Position of the text box on the original image. It returns the coordinates of the four points: top-left, top-right, bottom-right, and bottom-left.
    These coordinates are returned only when return_text_location is set to true.
  result.front.portrait_location.[N].[N]
    array<integer>    Position of the profile on the original image
  result.front.detect_reproduce_result
    boolean    Whether the ID card is recaptured.
    - true: The ID card is recaptured.
    - false: The ID card is not recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.front.detect_copy_result
    boolean    Whether the ID card in the image is a black-and-white copy of the original ID card.
    - true: The ID card in the image is a copy.
    - false: The ID card in the image is the original.
    This parameter is returned only when detect_copy is set to true.
  result.front.detect_tampering_result
    boolean    Whether the ID card image has been edited using Photoshop.
    - true: The image has been edited.
    - false: The image has not been edited.
    This parameter is returned only when detect_tampering is set to true.
  result.front.detect_border_integrity_result
    boolean    Whether ID card borders are complete.
    - true: The borders are incomplete.
    - false: The borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.front.detect_blocking_within_border_result
    boolean    Whether the ID card is blocked within its borders.
    - true: The ID card is blocked within its borders.
    - false: The ID card is not blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
  result.front.detect_blur_result
    boolean    Whether the ID card is blurry.
    - true: The ID card image is blurry.
    - false: The image is clear.
    This parameter is returned only when detect_blur is set to true.
  result.front.detect_interim_result
    boolean    Whether the ID card is a temporary one.
    - true: The ID card is a temporary one.
    - false: The ID card is not a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.front.detect_glare_result
    boolean    Whether the ID card is glaring.
    - true: The ID card is glaring.
    - false: The ID card is not glaring.
    This parameter is returned only when detect_glare is set to true.
  result.front.score_info.tampering_score
    integer    Alarm score for whether the ID card image has been edited using Photoshop. The higher the score, the more likely it is that the image has been edited using Photoshop.
    This parameter is returned only when detect_tampering is set to true.
  result.front.score_info.interim_score
    integer    Alarm score for whether the ID card is a temporary one. The higher the score, the more likely it is that the ID card is a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.front.score_info.reproduce_score
    integer    Alarm score for whether the ID card in the image is recaptured. The higher the score, the more likely it is that the ID card is recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.front.score_info.copy_score
    integer    Alarm score for whether the ID card in the image is a copy of the original one. The higher the score, the more likely it is that the ID card is a copy.
    This parameter is returned only when detect_copy is set to true.
  result.front.score_info.border_integrity_score
    integer    Alarm score for whether ID card borders are complete. The higher the score, the more likely it is that the ID card borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.front.score_info.blur_score
    integer    Alarm score for whether the ID card image is blurry. The higher the score, the more likely it is that the ID card image is blurry.
    This parameter is returned only when detect_blur is set to true.
  result.front.score_info.glare_score
    integer    Alarm score for whether the ID card is glaring. The higher the score, the more likely it is that the ID card is glaring.
    This parameter is returned only when detect_glare is set to true.
  result.front.score_info.blocking_within_border_score
    integer    Alarm score for whether the ID card is blocked within its borders. The higher the score, the more likely it is that the ID card is blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
  result.back.issue
    string    Issuing authority.
  result.back.valid_from
    string    Date of issue.
  result.back.valid_to
    string    Date of expiry.
  result.back.adjusted_image
    string    Base64 code of the ID card image.
    > Note:
    - This field is returned only when the return_adjusted_image input parameter is set to true.
  result.back.verification_result.valid_date
    boolean    Whether the current date is within the validity period.
    - true: The current date is within the validity period.
    - false: The current date is not within the validity period.
    If the recognition result is a single-sided result and the ID card image is the profile side, the default value is false. If the input parameter side is set to double_side, this parameter exists only in the back directory.
    This parameter is returned only when return_verification is set to true.
  result.back.verification_result.valid_validity_period
    boolean    Whether the validity period of the ID card is valid.
    - true: The validity period of the ID card is valid.
    - false: The validity period of the ID card is invalid.
    If the recognition result is a single-sided result and the ID card image is the profile side, the default value is false. If the input parameter side is set to double_side, this parameter exists only in the back directory.
    This parameter is returned only when return_verification is set to true.
  result.back.text_location
    object    Position of the text box on the original image. It returns the coordinates of the four points: top-left, top-right, bottom-right, and bottom-left.
    These coordinates are returned only when return_text_location is set to true.
  result.back.detect_reproduce_result
    boolean    Whether the ID card is recaptured.
    - true: The ID card is recaptured.
    - false: The ID card is not recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.back.detect_copy_result
    boolean    Whether the ID card image is a black-and-white copy.
    - true: The ID card in the image is a copy.
    - false: The ID card in the image is the original.
    This parameter is returned only when detect_copy is set to true.
  result.back.detect_tampering_result
    boolean    Whether the ID card image has been edited using Photoshop.
    - true: The image has been edited.
    - false: The image has not been edited.
    This parameter is returned only when detect_tampering is set to true.
  result.back.detect_border_integrity_result
    boolean    Whether ID card borders are complete.
    - true: The borders are incomplete.
    - false: The borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.back.detect_blocking_within_border_result
    boolean    Whether the ID card is blocked within its borders.
    - true: The ID card is blocked within its borders.
    - false: The ID card is not blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
  result.back.detect_blur_result
    boolean    Whether the ID card is blurry.
    - true: The ID card image is blurry.
    - false: The image is clear.
    This parameter is returned only when detect_blur is set to true.
  result.back.detect_interim_result
    boolean    Whether the ID card is a temporary one.
    - true: The ID card is a temporary one.
    - false: The ID card is not a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.back.detect_glare_result
    boolean    Whether the ID card is glaring.
    - true: The ID card is glaring.
    - false: The ID card is not glaring.
    This parameter is returned only when detect_glare is set to true.
  result.back.score_info.tampering_score
    integer    Alarm score for whether the ID card image has been edited using Photoshop. The higher the score, the more likely it is that the image has been edited using Photoshop.
    This parameter is returned only when detect_tampering is set to true.
  result.back.score_info.interim_score
    integer    Alarm score for whether the ID card is a temporary one. The higher the score, the more likely it is that the ID card is a temporary one.
    This parameter is returned only when detect_interim is set to true.
  result.back.score_info.reproduce_score
    integer    Alarm score for whether the ID card in the image is recaptured. The higher the score, the more likely it is that the ID card is recaptured.
    This parameter is returned only when detect_reproduce is set to true.
  result.back.score_info.copy_score
    integer    Alarm score for whether the ID card in the image is a copy of the original one. The higher the score, the more likely it is that the ID card is a copy.
    This parameter is returned only when detect_copy is set to true.
  result.back.score_info.border_integrity_score
    integer    Alarm score for whether ID card borders are complete. The higher the score, the more likely it is that the ID card borders are complete.
    This parameter is returned only when detect_border_integrity is set to true.
  result.back.score_info.blur_score
    integer    Alarm score for whether the ID card image is blurry. The higher the score, the more likely it is that the ID card image is blurry.
    This parameter is returned only when detect_blur is set to true.
  result.back.score_info.glare_score
    integer    Alarm score for whether the ID card is glaring. The higher the score, the more likely it is that the ID card is glaring.
    This parameter is returned only when detect_glare is set to true.
  result.back.score_info.blocking_within_border_score
    integer    Alarm score for whether the ID card is blocked within its borders. The higher the score, the more likely it is that the ID card is blocked within its borders.
    This parameter is returned only when detect_blocking_within_border is set to true.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "address": "No. XX, XX Street, XX District, XX City, XX Province",
    "adjusted_image": "/9j/4AAQSkZJRgABAQAAAQAB....",
    "birth": "2000-03-06",
    "detect_copy_result": true,
    "detect_reproduce_result": true,
    "ethnicity": "Han",
    "name": "Zhang San",
    "number": "610XXXXXXXXXXXXXXX",
    "portrait_image": "/9j/4AAQSkZJRgABAQAAAQABAAD....",
    "sex": "Male",
    "verification_result": {
      "valid_birth": true,
      "valid_date": false,
      "valid_number": true,
      "valid_sex": true
    }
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
