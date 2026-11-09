# DebugLiveDataApiV2

This API is used to test whether a backend API is available.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/livedata-apis/{{ld_api_id}}/test`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --ld_api_id
    required    string    path    Backend API ID.
  --parameters.[N].default
    optional    string    body    Default value.
  --parameters.[N].description
    optional    string    body    Parameter description, which cannot contain < and >.
  --parameters.[N].in
    optional    string    body    Parameter location.
  --parameters.[N].name
    optional    string    body    Parameter name.
     - If the parameter is located in Headers or Parameters, the value can contain letters, digits, periods (.), hyphens (-), and underscores (_), and must start with a letter. The value is case-insensitive.
     - If the parameter is located in Body, it is named application/json, application/xml, or application/text. However, the key-value pair in Body is used as the parameter name and parameter value. For example, if the parameter name is application/json and the parameter value is {\"table\":\"apic01\",\"id\":\"1\"}, the backend uses table:apic01 and id:1 as input parameters.
     - Note: The parameter name must be unique. Otherwise, the parameters will be overwritten. When the parameters in Headers and Parameters are duplicate, the parameters will be overwritten. When the key-value pairs in Parameters and Body are duplicate, the parameters will be overwritten.
  --parameters.[N].required
    optional    boolean    body    Whether the parameter is mandatory. true: The parameter is mandatory. false: The parameter is optional.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA DebugLiveDataApiV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA DebugLiveDataApiV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "parameters": [
      {
        "default": "string",
        "description": "string",
        "in": "Headers",
        "name": "string",
        "required": true
      }
    ]
  },
  "path": {
    "instance_id": "value",
    "ld_api_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA DebugLiveDataApiV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  ld_api_id
    string    Backend API ID.
  test_date
    string    Test time.
  test_id
    integer    Test ID.
  test_method
    string    Request method.
  test_operator
    string    Project ID of the tester.
  test_request
    string    Request method.
  test_response
    string    Test response content.
  test_status_code
    string    Returned status code.
  test_used_time
    integer    Test duration.
  debug_log.[N]
    array<string>    Test log list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "debug_log": [
    "2021-04-20 16:52:47 | 226e613ca72f4997b87def5445dac75c | 111",
    "2021-04-20 16:52:47 | 226e613ca72f4997b87def5445dac75c | message:bbb"
  ],
  "ld_api_id": "bd42841c20184da6bbf457c6d8a06e37",
  "test_date": "2020-09-19T06:40:52Z",
  "test_id": 2524356,
  "test_method": "GET",
  "test_operator": "73d69ae0cfcf460190522d06b60f05ad",
  "test_request": "{\"apiUUID\":\"bd42841c20184da6bbf457c6d8a06e37\",\"method\":\"GET\",\"params\":[{\"paramDesc\":\"\",\"paramName\":\"header\",\"paramRequired\":\"0\",\"paramType\":\"Headers\",\"paramValue\":\"test\"}],\"testUrl\":\"/test/function\"}",
  "test_response": "Hello world!",
  "test_status_code": "200",
  "test_used_time": 29
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3084",
  "error_msg": "The livedata API does not exist, id: bd42841c20184da6bbf457c6d8a06e37"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
