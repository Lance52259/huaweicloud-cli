# ListDuplicateApisForAppV2

This API is used to query the APIs with path conflicts in a specified app.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/app-auths/duplicate-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --app_id
    required    string    query    App ID.
```

## Examples

```bash
hcloud ROMA ListDuplicateApisForAppV2 --cli-profile=profileName --project_id=value --instance_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apis.[N].duplicated_apis.[N].api_id
    string    API ID
  apis.[N].duplicated_apis.[N].api_name
    string    API name.
  apis.[N].duplicated_apis.[N].api_type
    string    API type.
     - self-owned: self-owned API
     - authorized: authorized API
  apis.[N].duplicated_apis.[N].group_id
    string    API group ID.
  apis.[N].duplicated_apis.[N].group_name
    string    Group name.
  apis.[N].duplicated_apis.[N].remark
    string    API description.
  apis.[N].match_mode
    string    Route matching mode.
     - SWA: prefix match
     - NORMAL: exact match
     The default value is NORMAL.
  apis.[N].req_method
    string    Request method.
  apis.[N].req_uri
    string    Access address of the API.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "duplicated_apis": [
        {
          "api_id": "e25fcb255a664e80aa40759d37d043e9",
          "api_name": "api_demo",
          "api_type": "self-owned",
          "group_id": "86d75a6b1d6c4cca99e1bed795074167",
          "group_name": "DEFAULT"
        },
        {
          "api_id": "d41f91f14ecc476fa9bdef54afb37f06",
          "api_name": "api_demo_duplicate",
          "api_type": "self-owned",
          "group_id": "c3053da9dcd54ffba3bf6e0fb7721a82",
          "group_name": "EchoDemo"
        }
      ],
      "match_mode": "NORMAL",
      "req_method": "GET",
      "req_uri": "/test/function"
    }
  ],
  "size": 1,
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:api_name. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 356de8eb7a8742168586e5daf5339965 does not exist"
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
