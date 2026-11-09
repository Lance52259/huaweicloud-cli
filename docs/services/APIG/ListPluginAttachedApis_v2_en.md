# ListPluginAttachedApis

This API is used to query the APIs to which a plug-in has been bound.
- Query APIs bound with a specified plug-in
- Pagination query
- Fuzzy query by API name
- APIs taken offline are also included.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/plugins/{{plugin_id}}/attached-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --plugin_id
    required    string    path    Plug-in ID.
  --api_id
    optional    string    query    API ID.
  --api_name
    optional    string    query    API name.
  --env_id
    optional    string    query    Environment ID.
  --group_id
    optional    string    query    Group ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --req_method
    optional    string    query    Request method.
  --req_uri
    optional    string    query    Request path.
  --tags
    optional    string    query    API tag. Multiple API tags can be specified. The relationship between multiple parameter values is OR. If this parameter is not specified, no filtering tag is specified. If this parameter is set to #no_tags#, APIs without tags are filtered.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListPluginAttachedApis/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListPluginAttachedApis/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "plugin_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "api_name": "value",
    "env_id": "value",
    "group_id": "value",
    "limit": 1,
    "offset": 1,
    "req_method": "value",
    "req_uri": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListPluginAttachedApis/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  apis.[N].api_id
    string    API ID.
  apis.[N].api_name
    string    API name.
    
    
    Enter 3 to 255 characters, starting with a letter or digit. Only letters, digits, and these special characters are allowed: -_./:()
  apis.[N].attached_time
    string    Binding time.
  apis.[N].auth_type
    string    API authentication mode.
    - NONE
    - APP
    - IAM
    - AUTHORIZER
  apis.[N].env_id
    string    ID of the environment for binding to the API.
  apis.[N].env_name
    string    Name of the environment for binding to the API.
  apis.[N].group_id
    string    ID of the API group to which the API belongs.
  apis.[N].group_name
    string    Name of the API group to which the API belongs.
  apis.[N].match_mode
    string    API matching mode.
    - SWA: Prefix match.
    - NORMAL: Exact match.
    
    Default value: NORMAL
  apis.[N].plugin_attach_id
    string    Plug-in binding record ID.
  apis.[N].publish_id
    string    Publishing record ID.
  apis.[N].remark
    string    API description.
  apis.[N].req_method
    string    Request method.
  apis.[N].req_protocol
    string    API request protocol.
    - HTTP
    - HTTPS
    - BOTH: Both HTTP and HTTPS are supported.
  apis.[N].req_uri
    string    Request address, which can contain request parameters enclosed with braces ({}). For example, /getUserInfo/{userId}. Special characters, such as asterisks (*), slashes (/), percent signs (%), hyphens (-), underscores (_), and periods (.), are allowed. It can contain a maximum of 512 characters and must comply with URI specifications.
    
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed.
    
    > The address must comply with the URI specifications.
  apis.[N].roma_app_id
    string    Integration application ID for ROMA instances. This parameter can be left blank.
  apis.[N].tags.[N]
    array<string>    Tags bound to the API. The default quota is 10. You can contact technical support to adjust the quota.
  apis.[N].type
    integer    API type.
    - 1: Public API.
    - 2: Private API.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "api_name": "Test_API",
      "attached_time": "2022-11-02T12:31:23.353Z",
      "auth_type": "IAM",
      "env_id": "DEFAULT_ENVIRONMENT_RELEASE_ID",
      "env_name": "RELEASE",
      "group_id": "b9be707660c5406394f8973e087bae20",
      "group_name": "DEFAULT",
      "match_mode": "NORMAL",
      "plugin_attach_id": "8aa097b00e9843efacb9c593d11b769e",
      "publish_id": "4739b3s5b729aa2237ef0d66dc635276",
      "remark": "API description.",
      "req_method": "GET",
      "req_protocol": "HTTP",
      "req_uri": "/test",
      "roma_app_id": "",
      "type": 1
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
  "error_code": "APIG.3068",
  "error_msg": "Plugin b294018ee0554156a875b3513e02e5b9 does not exist"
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
