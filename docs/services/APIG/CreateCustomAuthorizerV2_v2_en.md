# CreateCustomAuthorizerV2

This API is used to create a custom authorizer.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/authorizers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --authorizer_type
    required    string    body    Type of the custom authentication. Currently, only the function type FUNC is supported.
  --authorizer_uri
    required    string    body    Function URN.
  --name
    required    string    body    Custom authorizer name.
    
    It can contain 3 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  --type
    required    string    body    Custom authorizer type.
    
    - FRONTEND
    - BACKEND
    
    Modification is not allowed.
  --authorizer_alias_uri
    optional    string    body    Function alias URN.
    
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  --authorizer_version
    optional    string    body    Function version.
    
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  --identities.[N].location
    optional    string    body    Parameter location.
  --identities.[N].name
    optional    string    body    Parameter name.
  --identities.[N].validation
    optional    string    body    Parameter verification expression. The default value is null, indicating that no verification is performed.
  --ld_api_id
    optional    string    body    Custom backend ID.
    
    Currently, this parameter is not supported.
  --need_body
    optional    boolean    body    Indicates whether to send the body.
  --network_type
    optional    string    body    Function network architecture:
    - V1: non-VPC
    - V2: VPC
  --ttl
    optional    integer    body    Maximum cache age.
  --user_data
    optional    string    body    User data.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateCustomAuthorizerV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateCustomAuthorizerV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorizer_alias_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814:!v1",
    "authorizer_type": "FUNC",
    "authorizer_uri": "string",
    "authorizer_version": "v1",
    "identities": [
      {
        "location": "HEADER",
        "name": "header",
        "validation": "string"
      }
    ],
    "ld_api_id": "string",
    "name": "Authorizer_demo",
    "need_body": true,
    "network_type": "V1",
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
hcloud APIG CreateCustomAuthorizerV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  authorizer_alias_uri
    string    Function alias URN.
    
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  authorizer_type
    string    Type of the custom authentication. Currently, only the function type FUNC is supported.
  authorizer_uri
    string    Function URN.
  authorizer_version
    string    Function version.
    
    If both a function alias URN and version are passed, the alias URN will be used and the version will be ignored.
  identities.[N].location
    string    Parameter location.
  identities.[N].name
    string    Parameter name.
  identities.[N].validation
    string    Parameter verification expression. The default value is null, indicating that no verification is performed.
  ld_api_id
    string    Custom backend ID.
    
    Currently, this parameter is not supported.
  name
    string    Custom authorizer name.
    
    It can contain 3 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are allowed.
  need_body
    boolean    Indicates whether to send the body.
  network_type
    string    Function network architecture:
    - V1: non-VPC
    - V2: VPC
  ttl
    integer    Maximum cache age.
  type
    string    Custom authorizer type.
    
    - FRONTEND
    - BACKEND
    
    Modification is not allowed.
  user_data
    string    User data.
  create_time
    string    Creation time.
  id
    string    Custom authorizer ID.
  roma_app_id
    string    ID of the application to which the custom authorizer belongs.
    
    Currently, this parameter is not supported.
  roma_app_name
    string    Name of the application to which the custom authorizer belongs.
    
    Currently, this parameter is not supported.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "authorizer_alias_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814:!v1",
  "authorizer_type": "FUNC",
  "authorizer_uri": "urn:fss:xx-xxx-4:106506b9a92342df9a5025fc12351cfc:function:defau:apigDemo_1592617458814",
  "authorizer_version": "v1",
  "create_time": "2020-07-31T11:55:43Z",
  "id": "0d982c1ac3da493dae47627b6439fc5c",
  "identities": [
    {
      "location": "HEADER",
      "name": "header"
    }
  ],
  "name": "Authorizer_demo",
  "network_type": "V1",
  "ttl": 0,
  "type": "FRONTEND",
  "user_data": "authorizer_test"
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
