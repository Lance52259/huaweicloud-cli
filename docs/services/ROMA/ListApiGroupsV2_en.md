# ListApiGroupsV2

This API is used to query API groups.

 You can call this API to query all of your API groups.


- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/api-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --domain_name
    optional    string    query    Domain name.
  --id
    optional    string    query    API group ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --name
    optional    string    query    API group name.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. If multiple parameters need to support exact match, separate them with commas (,).
    
     Currently, name and domain_name are supported. Currently, only API group names are supported.
  --roma_app_id
    optional    string    query    Integration application ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListApiGroupsV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListApiGroupsV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "domain_name": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "roma_app_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListApiGroupsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  groups.[N].call_limits
    integer    Total number of times all APIs in the API group can be accessed. Set this parameter while considering the payload capacity of the backend service. By default, there is no limit on the number of API calls.
    
     This parameter is currently not supported.
  groups.[N].is_default
    integer    Indicates whether the API group is the default group.
  groups.[N].remark
    string    Description.
  groups.[N].roma_app_id
    string    ID of the integration application to which an API group belongs.
    
     This parameter is mandatory when the group version is V2.
  groups.[N].roma_app_name
    string    Name of the integration application to which the API group belongs.
  groups.[N].sl_domains.[N]
    array<string>    List of subdomain names that ROMA Connect automatically allocates to the API group.
  groups.[N].time_interval
    integer    Period of time for limiting the number of API calls.
    
     This parameter is currently not supported.
  groups.[N].time_unit
    string    Time unit for limiting the number of API calls.
    
     This parameter is currently not supported.
  groups.[N].version
    string    Group version.
    
     - V1: global group
     - V2: application-level group
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "is_default": 2,
      "name": "api_group_001",
      "on_sell_status": 2,
      "register_time": "2020-07-31T06:55:55Z",
      "remark": "group1",
      "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
      "sl_domains": [
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-07-31T06:55:55Z",
      "version": "V1"
    },
    {
      "id": "02a8ab3cb2784de5a096852829671ae7",
      "is_default": 2,
      "name": "api_group_002",
      "on_sell_status": 2,
      "register_time": "2020-06-24T15:29:42.421926Z",
      "remark": "group2",
      "sl_domain": "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
      "sl_domains": [
        "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
        "02a8ab3cb2784de5a096852829671ae7.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-06-24T15:29:42.421926Z",
      "version": "V1"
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
