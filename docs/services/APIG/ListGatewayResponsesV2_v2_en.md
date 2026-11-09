# ListGatewayResponsesV2

This API is used to query the responses of an API group.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups/{{group_id}}/gateway-responses`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    API group ID.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListGatewayResponsesV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListGatewayResponsesV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListGatewayResponsesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  responses.[N].create_time
    string    Creation time.
  responses.[N].default
    boolean    Indicates whether the group response is the default response.
  responses.[N].id
    string    Response ID.
  responses.[N].name
    string    Response name.
  responses.[N].responses.{*}.body
    string    Response body template.
  responses.[N].responses.{*}.headers.[N].key
    string    Key of the custom group response header, which can contain 1 to 128 characters of letters, digits, and hyphens (-).
  responses.[N].responses.{*}.headers.[N].value
    string    Value of the custom group response header, which is a string of 1 to 1,024 characters.
  responses.[N].responses.{*}.status
    integer    HTTP status code of the response. The value ranges from 200 to 599, but cannot be 444.
  responses.[N].responses.{*}.default
    boolean    Indicates whether the response is the default response.
  responses.[N].update_time
    string    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "responses": [
    {
      "create_time": "2020-08-12T06:52:02Z",
      "default": false,
      "id": "e839b367e10f4ab19d1c5008e476b83a",
      "name": "response_demo",
      "update_time": "2020-08-12T06:52:02Z"
    },
    {
      "create_time": "2020-07-31T11:39:23Z",
      "default": true,
      "id": "ed8e8c52ab0e4a1c9c809268e5002e64",
      "name": "default",
      "update_time": "2020-07-31T11:39:23Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:group_id. Please refer to the support documentation"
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
  "error_code": "APIG.3001",
  "error_msg": "API group c77f5e81d9cb4424bf704ef2b0ac7600 does not exist"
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
