# ListDeviceAuthorizers

This API is used by an application to query the custom authenticator list on the IoT platform.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/device-authorizers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. Unique identifier of each instance in the physical multi-tenant scenario. Mandatory for professional editions and recommended in other cases. Log in to the IoTDA console and choose **Overview** in the navigation pane to view the instance ID. For details, see [[Viewing Instance Details](https://support.huaweicloud.com/intl/en-us/usermanual-iothub/iot_01_0121.html)](tag:hws_hk).
  --Sp-Auth-Token
    optional    string    header    SP user token. Obtain it by calling the IoBPS service.
  --authorizer_name
    optional    string    query    **Parameter description**: name of a custom authenticator, which must be unique under a tenant.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --limit
    optional    integer    query    **Parameter description**: number of records to display on each page.
    **Value**: The value is an integer ranging from 1 to 50. The default value is **10**.
  --marker
    optional    string    query    **Parameter description**: ID of the last record in the previous query. The value is returned by the platform during the previous query. Records are queried in descending order of record IDs (the **marker** value). A newer record will have a larger ID. If **marker** is specified, only the records whose IDs are smaller than **marker** are queried. If **marker** is not specified, the query starts from the record with the largest ID, that is, the latest record. If all data needs to be queried in sequence, this parameter must be filled with the value of **marker** returned in the last query response each time.
    **Value**: a string of 24 hexadecimal characters. The default value is **ffffffffffffffffffffffff**.
  --offset
    optional    integer    query    **Parameter description**: If **offset** is set to *N*, the query starts from the *N+1* record after the last record in the previous query. The value is an integer ranging from 0 to 500. The default value is **0**. If **offset** is set to **0**, the output starts from the first record after the last record in the previous query. To ensure API performance, you can use this parameter together with **marker** to turn pages. For example, if there are 50 records on each page, you can directly specify **offset** to jump to the specified page within page 1 and 11. If you want to view records displayed on pages 12 to 22, you need to use the **marker** value returned on page 11 as the **marker** value for the next query.
    **Value**: The value is an integer ranging from 0 to 500. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA ListDeviceAuthorizers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA ListDeviceAuthorizers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "authorizer_name": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA ListDeviceAuthorizers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  authorizers.[N].authorizer_id
    string    **Parameter description**: custom authenticator ID.
  authorizers.[N].authorizer_name
    string    **Parameter description**: name of a custom authenticator, which must be unique under a tenant.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  authorizers.[N].func_name
    string    **Parameter description**: name of the function corresponding to the custom authenticator.
  authorizers.[N].func_urn
    string    **Parameter description**: function uniform resource name (URN), which uniquely identifies the function. It is the address of the processing function corresponding to the custom authenticator.
  authorizers.[N].signing_enable
    boolean    **Parameter description**: whether to enable signature authentication. After signature authentication is enabled, authentication information that does not meet signature requirements will be rejected to reduce invalid function calls. You are advised to perform signature authentication for security, which is enabled by default.
  authorizers.[N].default_authorizer
    boolean    **Parameter description**: whether the current custom authenticator is the default one. The default value is **false**. If this parameter is set to**true**, the current authenticator policy is used for authentication on all devices that support SNI unless otherwise specified.
  authorizers.[N].status
    string    **Parameter description**: whether to enable the authentication mode.
    - **ACTIVE**: The authentication is enabled.
    - **INACTIVE**: The authentication is disabled.
  authorizers.[N].cache_enable
    boolean    **Parameter description**: whether to enable the cache function. The default value is **false**. If this parameter is set to **true** and the device input parameters (username, client ID, password, certificate information, and function URN) remain unchanged, the cache result is directly used when the cache result exists. You are advised to set this parameter to **false** during debugging, set this parameter to **true** during production to avoid frequent function invoking.
  authorizers.[N].create_time
    string    Time when the custom authenticator is queried on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  authorizers.[N].update_time
    string    Time when the custom authenticator is updated and queried on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  page.count
    integer    Total number of records that meet the query conditions.
  page.marker
    string    ID of the last record in this query, which can be used in the next query.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "authorizers": [
    {
      "authorizer_id": "5c90fa7d3c4e4405e8525079",
      "authorizer_name": "myTest",
      "cache_enable": false,
      "create_time": "20231031T070547Z",
      "default_authorizer": false,
      "func_name": "mqtt_auth",
      "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:lates",
      "signing_enable": true,
      "status": "ACTIVE",
      "update_time": "20231031T070547Z"
    }
  ],
  "page": {
    "count": 10,
    "marker": "5c90fa7d3c4e4405e8525079"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
