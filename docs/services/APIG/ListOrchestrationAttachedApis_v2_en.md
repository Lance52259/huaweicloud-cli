# ListOrchestrationAttachedApis

This API is used to query the APIs to which a specified orchestration rule has been bound.
- APIs bound with a specified orchestration rule
- Pagination query
- Fuzzy query by API name

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/orchestrations/{{orchestration_id}}/attached-apis`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --orchestration_id
    required    string    path    Orchestration rule ID.
  --api_id
    optional    string    query    App ID
  --api_name
    optional    string    query    API name.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListOrchestrationAttachedApis/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListOrchestrationAttachedApis/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "orchestration_id": "value",
    "project_id": "value"
  },
  "query": {
    "api_id": "value",
    "api_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListOrchestrationAttachedApis/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    Start with a letter or digit with 3 to 255 characters. Only letters, digits, and these special characters are allowed: -_./:()
  apis.[N].attached_time
    string    Binding time.
  apis.[N].auth_type
    string    API authentication mode. Options: 
    - NONE
    - APP
    - IAM
    - AUTHORIZER
  apis.[N].group_id
    string    ID of the API group to which an API belongs.
  apis.[N].group_name
    string    Name of the API group to which the API belongs.
  apis.[N].match_mode
    string    API matching mode. Options: 
    
    
    - SWA: prefix match
    
    
    - NORMAL: normal match (absolute match)
    
    
    Default: NORMAL
  apis.[N].req_method
    string    Request method.
  apis.[N].req_uri
    string    Request address. It can contain request parameters enclosed with braces ({}). For example, /getUserInfo/{userId}. Special characters, such as asterisks (*), slashes (/), percent signs (%), hyphens (-), underscores (_), and periods (.), are allowed. It can contain a maximum of 512 characters and must comply with the URI specifications. 
    
    Environment variables are supported. Each must start with a letter and can consist of 3 to 32 characters. Only letters, digits, hyphens (-), and underscores (_) are allowed. 
    
    
    > The address must comply with the URI specifications.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apis": [
    {
      "api_id": "8aa097b00e9843efabc9c593d11b769d",
      "api_name": "api_demo",
      "attached_time": "2023-07-02T12:31:23.353Z",
      "auth_type": "IAM",
      "group_id": "b9be707660c5406394f8973e087bae20",
      "group_name": "group_demo",
      "match_mode": "NORMAL",
      "req_method": "GET",
      "req_uri": "/test"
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
