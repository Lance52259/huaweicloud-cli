# CreateApiGroupV2

This API is used to create an API group. An API group is an API management unit and the entry to a service. A subdomain name is returned as the access entry when an API group is created. APIs in an API group should be correlated with each other.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --ApiGroupCreate
    required    object    body    -
  --name
    required    string    body    API group name.
    
    The value can contain 3 to 255 characters, including letters, digits, and special characters (-_./():). It must start with a letter or digit.
  --remark
    optional    string    body    API group description.
  --roma_app_id
    optional    string    body    ID of the integration application to which the API group belongs.
    
    This parameter is required when the group version is V2.
    
    Currently, this parameter is not supported.
  --version
    optional    string    body    Group version.
    - V1: global group
    - V2: application-level group
    This parameter is not supported currently.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG CreateApiGroupV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG CreateApiGroupV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ApiGroupCreate": "value",
    "name": "value",
    "remark": "value",
    "roma_app_id": "value",
    "version": "value"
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
hcloud APIG CreateApiGroupV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "is_default": 2,
  "name": "api_group_001",
  "on_sell_status": 2,
  "register_time": "2020-07-31T06:55:55.383169068Z",
  "remark": "API group 1",
  "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
  "sl_domain_access_enabled": true,
  "sl_domains": [
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
    "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
  ],
  "status": 1,
  "update_time": "2020-07-31T06:55:55.383169299Z"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
