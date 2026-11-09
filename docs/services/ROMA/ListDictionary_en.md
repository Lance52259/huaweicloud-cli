# ListDictionary

This API is used to query dictionaries.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/dictionaries`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --code
    optional    string    query    Code of the dictionary to query. Fuzzy match by dictionary code is supported.
  --limit
    optional    string    query    Number of items displayed on each page.
  --name
    optional    string    query    Name of the dictionary to query. Fuzzy match by dictionary name is supported.
  --offset
    optional    string    query    Offset, which is greater than or equal to **0**.
  --parent_code
    optional    string    query    Parent dictionary code. The child dictionaries are returned. If this parameter is not specified, the top-level dictionaries are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListDictionary --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListDictionary --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "parent_code": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListDictionary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dictionaries.[N].code
    string    Dictionary code.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  dictionaries.[N].create_time
    string    Time when the dictionary was created.
  dictionaries.[N].extend_one
    string    Extended field 1.
     - Characters allowed: letters, digits, underscores (_), and spaces
  dictionaries.[N].extend_two
    string    Extended field 2.
     - Characters allowed: letters, digits, underscores (_), and spaces
  dictionaries.[N].id
    string    Dictionary ID.
  dictionaries.[N].name
    string    Dictionary name.
     - Characters allowed: letters, digits, underscores (_), and spaces
     - Constraints: The value must be unique in an instance.
  dictionaries.[N].order
    integer    Dictionary order. A smaller value indicates a higher order.
  dictionaries.[N].parent_code
    string    Parent dictionary code. If the value is null, the dictionary is a top-level dictionary.
  dictionaries.[N].remark
    string    Dictionary description.
  dictionaries.[N].type
    string    Dictionary type.
     - **system**: built-in dictionary of the system. It can be edited but cannot be deleted.
     - **user**: dictionary created by a user.
  dictionaries.[N].update_time
    string    Time when the dictionary was updated.
  size
    integer    Number of records displayed on the current page. The value must be less than or equal to the limit specified in the request.
  total
    integer    Total number of records, which is irrelevant to pagination.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dictionaries": [
    {
      "code": "string",
      "create_time": "2019-12-06T06:49:04Z",
      "extend_one": "string",
      "extend_two": "string",
      "id": "string",
      "name": "string",
      "order": 0,
      "parent_code": "string",
      "remark": "string",
      "type": "system",
      "update_time": "2019-12-06T06:49:04Z"
    }
  ],
  "size": 0,
  "total": 0
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
