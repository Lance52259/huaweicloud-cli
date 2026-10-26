# SwitchGaussMySqlProxyAlt

This API is used to enable or disable ALT for a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/alt`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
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
    
    Instance ID, which uniquely identifies an instance.
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --proxy_id
    required    string    path    **Definition**
    
    Proxy instance ID, which uniquely identifies a proxy instance.
    
    To obtain this value, see [Querying Proxy Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlProxyList.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **po01**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --alt_enabled
    required    string    body    **Definition**
    
    Whether ALT is enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **on**: enabled
    
    - **off**: disabled
    
    **Default Value**
    
    N/A
  --alt_for_readonly
    optional    string    body    **Definition**
    
    Whether read replica ALT is enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - **on**: enabled
    
    - **off**: disabled
    
    **Default Value**
    
    off
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB SwitchGaussMySqlProxyAlt --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB SwitchGaussMySqlProxyAlt --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alt_enabled": "value",
    "alt_for_readonly": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB SwitchGaussMySqlProxyAlt --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
