# RunSearch

This API is used to search for a specified service instance.

- Service: ImageSearch (ImageSearch)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mms/{{service_name}}/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_name
    required    string    path    Name of a service instance, which is specified when creating a service instance.
  --search_type
    required    string    body    Search type, which must be supported by the service instance. The search type list of a service instance can be configured when creating the service instance.
    > You can use an enumeration name or enumeration value (for example, IMAGE/0). The enumeration value may change. You are advised to use an enumeration name.
  --custom_num_tags.{*}.from
    optional    number    body    Lower bound of a value. By default, the lower bound is included.
  --custom_num_tags.{*}.to
    optional    number    body    Upper bound of a value. By default, the upper bound is included.
  --custom_tags.{*}.[N]
    optional    array<string>    body    User-defined character tag, which is used to filter data in a service instance by conditions. The tags are key-value pairs.
    - key: The value must be an existing key in **custom_tags** of the service instance. You can configure the key when creating a service instance or add a key when updating a service instance.
    - value: Tag value list. Data that matches one of the tag values is returned. The list length range is [1, 32], the tag value type is string, and the character length range is [1, 64].
  --image_base64
    optional    string    body    Base64 string of the image file. Specify either this parameter or **image_url** when searching for images. The requirements are as follows:
    - Format: Currently, only JPEG, JPG, PNG, BMP, and WEBP images are supported.
    - Size: The size of an image file cannot exceed 5 MB.
    - Resolution: By default, the shortest side of the image must be greater than 64 px and the longest side must be less than 4096 px. Some service types have special requirements. For details, see Service Type Description.
    - Others: The image cannot contain image rotation information.
  --image_url
    optional    string    body    Image file URL that can be accessed by the service. The value is a string of [1, 4096] characters. For image-based search, set either this parameter or **image_base64**.
  --keywords.[N]
    optional    array<string>    body    Keyword list. The number of keywords for search is [1, 10], and the keyword length is [1, 64]. This parameter is mandatory when the **KEYWORD** search type is used for search.
  --last_item.id
    optional    string    body    ID of a result.
  --last_item.score
    optional    number    body    Score of the result.
  --limit
    optional    integer    body    Number of returned search results. The default value is **10**. The value range is [1, 1000].
  --min_score
    optional    number    body    Minimum score of the returned search result, which is used to filter the search result by score. The value range is [0, 1].
    - Currently, this parameter is valid only for the **IMAGE/CATEGORY** search type.
  --offset
    optional    integer    body    Offset of the returned search result, that is, the search result whose sequence number is within [offset, offset+limit] is returned. The default value is **0**, and the value range is [0, N].
    - By default, the sum of **offset** and **limit** is less than or equal to 1000.
    - In scenarios where full recall is supported, **offset** must be set to **0**.
  --optional_params.box
    optional    string    body    Coordinates of the target rectangular box. If this parameter is specified, the box is directly used as the target without object detection. The format is ""x1,y1,x2,y2"" (without spaces). ""x1,y1"" indicates the coordinate of the upper left corner of the object, and ""x2,y2"" indicates the coordinate of the lower right corner of the object. The specific requirements are as follows:
    - 0 <= x1 < x2 <= width. By default, the value of x2 - x1 must be greater than or equal to 15. For details, see Service Type Description.
    - 0 <= y1 < y2 <= height. By default, the value of y2 - y1 must be greater than or equal to 15. For details, see Service Type Description.
  --optional_params.category
    optional    integer    body    Object category. If this parameter is specified, it is used as the category without object classification. For details about the category information, see Service Type Description.
  --optional_params.collapse_key
    optional    string    body    Deduplication tag name. The value must be an existing key in **custom_tags** of the service instance.
    - If this parameter is specified, data with the same value under the specified key is deduplicated and only the data with the highest score is retained.
    - Data without this tag is directly filtered out.
  --optional_params.do_cls
    optional    boolean    body    Indicates whether to perform object classification. The default value is **true**.
  --optional_params.do_det
    optional    boolean    body    Indicates whether to perform object detection. The default value is **true**.
  --optional_params.max_scan_num
    optional    integer    body    Maximum number of nodes that can be scanned. The default value is 10000. A larger value indicates a higher precision and slower query speed.
  --optional_params.nprobe
    optional    integer    body    Number of center points. The default value is 100. A larger value indicates a higher precision and slower query speed.
  --optional_params.text_lang
    optional    string    body    Enumerated value of the language type of a text string.
  --text
    optional    string    body    Text string, with the length of [1, 512] characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunSearch/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunSearch/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_num_tags": {
      "{*}": {
        "from": 0,
        "to": 0
      }
    },
    "custom_tags": {
      "{*}": [
        {}
      ]
    },
    "image_base64": "string",
    "image_url": "string",
    "keywords": [
      {}
    ],
    "last_item": {
      "id": "string",
      "score": 0
    },
    "limit": 0,
    "min_score": 0,
    "offset": 0,
    "optional_params": {
      "box": "string",
      "category": 0,
      "collapse_key": "string",
      "do_cls": true,
      "do_det": true,
      "max_scan_num": 0,
      "nprobe": 0,
      "text_lang": "zh"
    },
    "search_type": "IMAGE",
    "text": "string"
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
hcloud ImageSearch RunSearch/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    After the search is complete, **success** is returned.
  data.items.[N].id
    string    Data ID.
  data.items.[N].score
    number    Data matching score.
  data.items.[N].source.desc
    string    Data description.
  data.items.[N].source.custom_tags.{*}
    string    User-defined character tag.
  data.items.[N].source.custom_num_tags.{*}
    number    User-defined value tag.
  data.items.[N].source.keywords.[N]
    array<string>    Data keyword list.
  data.search_info.total_num
    integer    Total number of search records.
  data.search_info.return_num
    integer    Total number of returned results.
  data.search_info.search_time
    integer    Duration of the search process, in milliseconds.
  data.search_info.last_item.score
    number    Score of the result.
  data.search_info.last_item.id
    string    ID of a result.
  data.image_info.box
    string    Body box used for search.
  data.image_info.category
    integer    Sequence number of the object category used for search.
  data.image_info.category_name
    string    Name of the object category used for search.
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
      "box": "26,223,771,704",
      "category": 11,
      "category_name": "electronics",
      "objects": [
        {
          "box": "26,223,771,704",
          "category": 11,
          "category_name": "electronics"
        },
        {
          "box": "55,66,420,315",
          "category": 0,
          "category_name": "others"
        }
      ]
    },
    "items": [
      {
        "id": "electronics_01",
        "score": 1,
        "source": {
          "custom_num_tags": {
            "year": 2022
          },
          "custom_tags": {
            "brand": "HUAWEI"
          },
          "desc": "The heavens and the earth, the nature, the universe of my heart."
        }
      }
    ],
    "search_info": {
      "return_num": 1,
      "search_time": 512,
      "total_num": 10
    }
  },
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "MMS.0003",
  "error_msg": "Invalid parameter: custom_tags"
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
