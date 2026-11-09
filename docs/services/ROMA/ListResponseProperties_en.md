# ListResponseProperties

This API is used to query reponse attributes.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/link/instances/{{instance_id}}/services/{{service_id}}/commands/{{command_id}}/responses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --command_id
    required    integer    path    Command ID.
  --instance_id
    required    string    path    Instance ID.
  --service_id
    required    string    path    Service ID.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --response_id
    optional    integer    query    Response attribute ID.
  --response_name
    optional    string    query    Response attribute name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListResponseProperties --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListResponseProperties --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "command_id": 1,
    "instance_id": "value",
    "project_id": "value",
    "service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "response_id": 1,
    "response_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListResponseProperties --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].data_type
    string    Attribute data type. Enumerated values are case-sensitive. If data_type is set to number, the enumerated value is a number ranging from ±1.0 x 10^-28 to ±7.9228 x 10^28. If data_type is set to string, the enumerated value is a character string. If data_type is set to integer, the enumerated value is an integer. If data_type is set to datetime, the enumerated value is the time in the format of yyyyMMddTHHmmss. If data_type is set to json, the enumerated value uses the user-defined JSON format.
  items.[N].description
    string    Description, which contains a maximum of 200 characters.
  items.[N].enum_list
    string    Array of enumerated values of the string type. The values are separated by commas (,).
  items.[N].max
    string    Maximum value. This parameter is valid when data_type is set to integer or number.
  items.[N].max_length
    integer    Maximum length of a character string. This parameter is available if data_type is set to string, datetime, or json.
  items.[N].min
    string    Minimum value. This parameter is available if data_type is set to integer or number.
  items.[N].property_id
    integer    Attribute ID.
  items.[N].property_name
    string    Attribute name, which is a string of 2 to 50 characters containing letters, digits, hyphens (-), and underscores (_). The value must start with a letter.
  items.[N].required
    integer    Whether a field is mandatory. The options are as follows: 0: no; 1: yes.
  items.[N].step
    string    Step. This parameter is available if data_type is set to integer or number.
  items.[N].unit
    string    Attribute unit.
  size
    integer    Number of records displayed on each page.
  total
    integer    Total.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "data_type": "datetime",
      "description": null,
      "enum_list": null,
      "max": 65536,
      "max_length": "10",
      "min": 0,
      "property_id": 3320,
      "property_name": "p2",
      "required": 0,
      "step": 1,
      "unit": "yuan"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SCB.00000000",
  "error_msg": "Parameter is not valid for operation [romalink.link-services-responses.pageQueryCommandResponse]. Parameter is [command_id]. Processor is [path].",
  "requestId": "cb39e78a-afd3-4e04-901d-70468b1c23dc-1619602712496-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ROMA.00110006",
  "error_msg": "The resource does not exist. Check whether the resource ID 1 is correct.",
  "requestId": "13984193-ca65-4954-9b7f-4b7d680399d6-1619678681445-cnnorth7a-P-romalink-service01"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ROMA.00110002",
  "error_msg": "The instance does not exist. project_id: 397cd10b30544c588b2f4a56d83856c4, instance_id: f3bb386a-23ec-47aa-9943-4c60ac658611",
  "request_id": "c8c06d0a-be92-4fdf-9d10-bc20131ab158-1619593104919-cnnorth7a-P-romalink-service01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
