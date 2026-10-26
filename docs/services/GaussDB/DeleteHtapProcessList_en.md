# DeleteHtapProcessList

This API is used to delete sessions of an HTAP instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/htap/process`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Standard HTAP instance ID, which is compliant with the UUID format. You can obtain the value by calling the API [Querying HTAP Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListHtapInstanceInfo.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in17**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --process_list.[N]
    required    array<string>    body    **Definition**
    
    Session IDs of an HTAP instance. You can obtain the value by calling the API [Querying the Current Sessions of an HTAP Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowHtapProcessList.html).
    
    **Constraints**
    
    The number of instance session IDs cannot exceed 20.
    
    **Range**
    
    N/A
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB DeleteHtapProcessList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB DeleteHtapProcessList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "process_list": [
      {}
    ]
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
hcloud GaussDB DeleteHtapProcessList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    
    Response results.
    
    **Range**
    
    - success
    - failed
  msg
    string    **Definition**
    
    Response error information.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "msg": "success",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "Instance not found."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.280292",
  "error_msg": "Invalid database username."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
