# RunDeleteData

This API is used to delete the data of a specified service instance. You can delete data based on specified IDs and conditions.

- Service: ImageSearch (ImageSearch)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mms/{{service_name}}/data/delete`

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
    optional    array<string>    body    User-defined character tag, which is used to delete data in a service instance by conditions. The tags are key-value pairs.
    - key: The value must be an existing key in **custom_tags** of the service instance. You can configure the key when creating a service instance or add a key when updating a service instance.
    - value: Tag value list. Data that matches one of the tag values is returned. The list length range is [1, 32], the tag value type is string, and the character length range is [1, 64].
  --force
    optional    boolean    body    Indicates whether to delete data idempotently. The default value is **false**. This parameter is valid only for the deletion of a specified ID.
    - **false**: An error message is returned when the data does not exist.
    - **true**: A success message is returned when the data does not exist. This value is used in idempotent deletion scenarios.
  --item_id
    optional    string    body    ID of a service instance. The value is a string of [1, 256] characters.
    - At least one of **item_id**, **custom_tags**, and **custom_num_tags** must be specified to support the ID-based or condition-based data deletion in a service instance.
    - If the **item_id** parameter is specified, data with the specified ID is deleted. Otherwise, the condition-based deletion is performed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunDeleteData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunDeleteData/v2 --skeleton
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
    "force": true,
    "item_id": "string"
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
hcloud ImageSearch RunDeleteData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    After the data is deleted, **success** is returned.
  data.items.[N].id
    string    Data ID.
  data.delete_info.total_num
    integer    Total number of results that match the search criteria.
  data.delete_info.delete_num
    integer    Total number of deleted results. Currently, up to 100 results can be deleted at a time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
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
