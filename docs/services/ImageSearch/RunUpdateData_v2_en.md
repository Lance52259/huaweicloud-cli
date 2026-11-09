# RunUpdateData

This API is used to update data in a specified service instance.

- Service: ImageSearch (ImageSearch)
- API Version: v2
- Request: `POST /v2/{{project_id}}/mms/{{service_name}}/data/update`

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ImageSearch RunUpdateData/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunUpdateData/v2 --skeleton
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
hcloud ImageSearch RunUpdateData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    After the data is updated, **success** is returned.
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
