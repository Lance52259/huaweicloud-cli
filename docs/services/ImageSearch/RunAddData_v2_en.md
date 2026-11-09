# RunAddData

This API is used to add data to a specified service instance.

- Service: ImageSearch (ImageSearch)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mms/{{service_name}}/data/add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_name
    required    string    path    Name of a service instance, which is specified when creating a service instance.
  --item_id
    required    string    body    ID of a service instance. The value is a string of [1, 256] characters.
  --custom_num_tags.{*}
    optional    number    body    User-defined value tag, which is used for condition-based filtering. The tags are key-value pairs.
    - **key**: The value must be an existing key in **custom_num_tags** ofn the service instance. You can configure the key when creating a service instance or add a key when updating a service instance.
    - **value**: The value is a number in double format.
  --custom_tags.{*}
    optional    string    body    User-defined character tag, which is used for condition-based filtering. The tags are key-value pairs.
    - key: The value must be an existing key in **custom_tags** of the service instance. You can configure the key when creating a service instance or add a key when updating a service instance.
    - value: The value is a string of [1, 64] characters.
  --desc
    optional    string    body    Description of the data. The value is a string of [1, 2048] characters.
  --force
    optional    boolean    body    Indicates whether to forcibly add data. The default value is **false**.
    - **false**: Do not add data if the data already exists.
    - **true**: Add data and overwrite the existing data.
  --image_base64
    optional    string    body    Base64 string of the image file. Specify either this parameter or **image_url** when importing images. The requirements are as follows:
    - Format: Currently, only JPEG, JPG, PNG, BMP and WEBP images are supported.
    - Size: The size of an image file cannot exceed 5 MB.
    - Resolution: By default, the shortest side of the image must be greater than 64 px and the longest side must be less than 4096 px. Some service types have special requirements. For details, see Service Type Description.
    - Others: The image cannot contain image rotation information.
  --image_url
    optional    string    body    Image file URL that can be accessed by the service. The value is a string of [1, 4096] characters. When images are imported to the database, either this parameter or **image_base64** must be set.
  --keywords.[N]
    optional    array<string>    body    Keyword list. The number of keywords is [1, 100], and the keyword length is [1, 64]. Specify this parameter when adding data to a service instance that supports keyword search. Otherwise, a keyword is automatically generated.
  --optional_params.box
    optional    string    body    Coordinates of the target rectangular box. If this parameter is specified, the box is directly used as the target without object detection. The format is ""x1,y1,x2,y2"" (without spaces). ""x1,y1"" indicates the coordinate of the upper left corner of the object, and ""x2,y2"" indicates the coordinate of the lower right corner of the object. The specific requirements are as follows:
    - 0 <= x1 < x2 <= width. By default, the value of x2 - x1 must be greater than or equal to 15. For details, see Service Type Description.
    - 0 <= y1 < y2 <= height. By default, the value of y2 - y1 must be greater than or equal to 15. For details, see Service Type Description.
  --optional_params.category
    optional    integer    body    Object category. If this parameter is specified, it is used as the category without object classification. For details about the category information, see Service Type Description.
  --optional_params.do_cls
    optional    boolean    body    Indicates whether to perform object classification. The default value is **true**.
  --optional_params.do_det
    optional    boolean    body    Indicates whether to perform object detection. The default value is **true**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunAddData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunAddData/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_num_tags": {
      "{*}": 1
    },
    "custom_tags": {
      "{*}": "value"
    },
    "desc": "string",
    "force": true,
    "image_base64": "string",
    "image_url": "string",
    "item_id": "string",
    "keywords": [
      {}
    ],
    "optional_params": {
      "box": "string",
      "category": 0,
      "do_cls": true,
      "do_det": true
    }
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ImageSearch RunAddData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    After the data is added, **success** is returned.
  data.image_info.objects.[N].box
    string    Object box.
  data.image_info.objects.[N].category
    integer    Sequence number of an object category.
  data.image_info.objects.[N].category_name
    string    Name of the object category.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "image_info": {
      "objects": [
        {
          "box": "26,223,771,704",
          "category": 11,
          "category_name": "electronics"
        }
      ]
    }
  },
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MMS.0003",
  "error_msg": "Invalid parameter: item_id"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "MMS.0001",
  "error_msg": "Request is unauthorized."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "MMS.1015",
  "error_msg": "Process INDEX failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
