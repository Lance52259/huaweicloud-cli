# ShowDetailsOfCustomAuthorizersV2

Querying Details of a Custom Authorizer

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/authorizers/{{authorizer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --authorizer_id
    required    string    path    Custom authorizer ID.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA ShowDetailsOfCustomAuthorizersV2 --cli-profile=profileName --project_id=value --authorizer_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  authorizer_type
    string    Type of the custom authentication function.
     - LD: custom backend function
     - FUNC: FunctionGraph function
  authorizer_uri
    string    Function URN.
    
     Note: To use a custom backend function API, the API request method must be POST and the API status must be Deployed.
  identities.[N].location
    string    Parameter location.
  identities.[N].name
    string    Parameter name.
  identities.[N].validation
    string    Parameter verification expression. The default value is null, indicating that no verification is performed.
  ld_api_id
    string    Custom backend service ID.
    
     This parameter is mandatory when the type of the user-defined authentication function is LD.
  name
    string    Custom authorizer name.
     The value contains 3 to 64 characters, including letters, digits, and underscores (_). The value must start with a letter.
  need_body
    boolean    Indicates whether to send request body.
  ttl
    integer    Cache time.
  type
    string    Custom authorizer type.
    
     - FRONTEND
     - BACKEND
  user_data
    string    User data.
  create_time
    string    Creation time.
  id
    string    Custom authorizer ID.
  roma_app_id
    string    ID of the application to which the custom authorizer belongs.
  roma_app_name
    string    Name of the application to which the custom authorizer belongs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorizer_type": "LD",
  "authorizer_uri": "/test",
  "create_time": "2020-09-23T02:32:10Z",
  "id": "0d982c1ac3da493dae47627b6439fc5c",
  "identities": [
    {
      "location": "HEADER",
      "name": "header"
    }
  ],
  "name": "Authorizer_demo",
  "need_body": true,
  "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
  "roma_app_name": "app-demo",
  "ttl": 5,
  "type": "FRONTEND"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:type. Please refer to the support documentation"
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
  "error_code": "APIG.3081",
  "error_msg": "authorizer with id: 0d982c1ac3da493dae47627b6439fc5c not found"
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
