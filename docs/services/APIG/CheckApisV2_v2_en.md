# CheckApisV2

This API is used to verify the API definition, that is, whether the API path or name already exists.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ApiCheckInfoV2
    required    object    body    -
  --api_id
    optional    string    body    ID of the API to be compared.
  --group_id
    optional    string    body    Group ID.
    
    This parameter is mandatory for checking for duplicate API definitions in the group.
  --match_mode
    optional    string    body    API matching mode:
    - SWA: Prefix match
    - NORMAL: Exact match
    
    This parameter is mandatory when type is set to path.
  --name
    optional    string    body    API name.
    
    This parameter is mandatory when type is set to name.
  --req_method
    optional    string    body    Request method.
    
    This parameter is mandatory when type is set to path.
  --req_uri
    optional    string    body    Access address of the API.
    
    This parameter is mandatory when type is set to path.
  --roma_app_id
    optional    string    body    Integration application ID.
    
    This is not supported currently.
  --type
    optional    string    body    Verification type:
    - path: path type
    - name: name type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CheckApisV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CheckApisV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ApiCheckInfoV2": "value",
    "api_id": "value",
    "group_id": "value",
    "match_mode": "value",
    "name": "value",
    "req_method": "value",
    "req_uri": "value",
    "roma_app_id": "value",
    "type": "value"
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
hcloud APIG CheckApisV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.3202",
  "error_msg": "The API name already exists, api_name:api_demo"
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
