# CreateCustomAuthorizerV2

Creating a Custom Authorizer

- Service: ROMA (ROMA)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apic/instances/{{instance_id}}/authorizers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --authorizer_type
    required    string    body    Type of the custom authentication function.
     - LD: custom backend function
     - FUNC: FunctionGraph function
  --authorizer_uri
    required    string    body    Function URN.
    
     Note: To use a custom backend function API, the API request method must be POST and the API status must be Deployed.
  --name
    required    string    body    Custom authorizer name.
     The value contains 3 to 64 characters, including letters, digits, and underscores (_). The value must start with a letter.
  --type
    required    string    body    Custom authorizer type.
    
     - FRONTEND
     - BACKEND
  --identities.[N].location
    optional    string    body    Parameter location.
  --identities.[N].name
    optional    string    body    Parameter name.
  --identities.[N].validation
    optional    string    body    Parameter verification expression. The default value is null, indicating that no verification is performed.
  --ld_api_id
    optional    string    body    Custom backend service ID.
    
     This parameter is mandatory when the type of the user-defined authentication function is LD.
  --need_body
    optional    boolean    body    Indicates whether to send request body.
  --ttl
    optional    integer    body    Cache time.
  --user_data
    optional    string    body    User data.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA CreateCustomAuthorizerV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA CreateCustomAuthorizerV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorizer_type": "LD",
    "authorizer_uri": "'/test/ldapi'",
    "identities": [
      {
        "location": "HEADER",
        "name": "header",
        "validation": "string"
      }
    ],
    "ld_api_id": "2f808c7853804d1e8ad82ec72385b3fc",
    "name": "Authorizer_demo",
    "need_body": true,
    "ttl": 5,
    "type": "FRONTEND",
    "user_data": "authorizer_test"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA CreateCustomAuthorizerV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "authorizer_type": "LD",
  "authorizer_uri": "/test",
  "create_time": "2020-09-23T02:32:10.354159293Z",
  "id": "0d982c1ac3da493dae47627b6439fc5c",
  "identities": [
    {
      "location": "HEADER",
      "name": "header"
    }
  ],
  "name": "Authorizer_demo",
  "need_body": true,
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
  "error_code": "APIG.3019",
  "error_msg": "The function URN does not exist"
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
