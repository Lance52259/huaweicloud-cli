# RunCheckData

This API is used to check the data in a specified service instance. You can check data based on specified IDs and conditions.

- Service: ImageSearch (ImageSearch)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mms/{{service_name}}/data/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_name
    required    string    path    Name of a service instance, which is specified when creating a service instance.
  --custom_num_tags.{*}.from
    optional    number    body    Lower bound of a value. By default, the lower bound is included.
  --custom_num_tags.{*}.to
    optional    number    body    Upper bound of a value. By default, the upper bound is included.
  --custom_tags.{*}.[N]
    optional    array<string>    body    Customized character tag, which is used to search for data in a service instance by conditions. The tags are key-value pairs.
    - key: The value must be an existing key in **custom_tags** of the service instance. You can configure the key when creating a service instance or add a key when updating a service instance.
    - value: Tag value list. Data that matches one of the tag values is returned. The list length range is [1, 32], the tag value type is string, and the character length range is [1, 64].
  --item_id
    optional    string    body    ID of a service instance. The value is a string of [1, 256] characters.
    - At least one of **item_id**, **custom_tags**, and **custom_num_tags** must be specified to support the ID-based or condition-based data check in a service instance.
    - If the **item_id** parameter is specified, data with the specified ID is checked. Otherwise, the condition-based check is performed.
  --last_item.id
    optional    string    body    ID of a result.
  --last_item.score
    optional    number    body    Score of the result.
  --limit
    optional    integer    body    Number of returned check results. The default value is **10**. The value ranges from 1 to 100. This parameter is valid only for condition-based check.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunCheckData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunCheckData/v2 --skeleton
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
    "item_id": "string",
    "last_item": {
      "id": "string",
      "score": 0
    },
    "limit": 0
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
hcloud ImageSearch RunCheckData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    After the data check is complete, **success** is returned.
  data.existed
    boolean    Indicates whether the data exists. If the data exists, **true** is returned. If the data does not exist, **false** is returned. This parameter is included only when data with the specified ID is checked.
  data.item_info.desc
    string    Data description.
  data.item_info.custom_tags.{*}
    string    User-defined character tag.
  data.item_info.custom_num_tags.{*}
    number    User-defined value tag.
  data.item_info.keywords.[N]
    array<string>    Data keyword list.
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
  data.check_info.total_num
    integer    Total number of results that match the search criteria.
  data.check_info.return_num
    integer    Total number of returned results.
  data.check_info.last_item.score
    number    Score of the result.
  data.check_info.last_item.id
    string    ID of a result.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "existed": true,
    "item_info": {
      "custom_num_tags": {
        "year": 2022
      },
      "custom_tags": {
        "brand": "HUAWEI"
      },
      "desc": "The heavens and the earth, the nature, the universe of my heart."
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
