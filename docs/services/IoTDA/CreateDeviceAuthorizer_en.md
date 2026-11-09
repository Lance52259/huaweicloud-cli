# CreateDeviceAuthorizer

This API is used by an application to create a custom authenticator on the IoT platform. You can use function services to customize the logic to authenticate devices connected to the platform.
- A maximum of 10 custom authenticators can be configured for a single instance.
- This API is supported only by standard and enterprise editions.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/device-authorizers`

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
    required    string    body    **Parameter description**: name of a custom authenticator, which must be unique under a tenant.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --func_urn
    required    string    body    **Parameter description**: function uniform resource name (URN), which uniquely identifies the function. It is the address of the processing function corresponding to the custom authenticator.
  --cache_enable
    optional    boolean    body    **Parameter description**: whether to enable the cache function. The default value is **false**. If this parameter is set to **true** and the device input parameters (username, client ID, password, certificate information, and function URN) remain unchanged, the cache result is directly used when the cache result exists. You are advised to set this parameter to **false** during debugging, set this parameter to **true** during production to avoid frequent function invoking.
  --default_authorizer
    optional    boolean    body    **Parameter description**: whether the current custom authenticator is the default one. The default value is **false**. If this parameter is set to**true**, the current authenticator policy is used for authentication on all devices that support SNI unless otherwise specified.
  --signing_enable
    optional    boolean    body    **Parameter description**: whether to enable signature authentication (enabled by default). You are advised to enable this function. If this function is enabled, authentication information that does not meet signature requirements will be rejected to reduce invalid function calls, and **signing_token** and **signing_public_key** are mandatory.
  --signing_public_key
    optional    string    body    **Parameter description**: public secret for signature authentication. Used to check whether the signature information carried by the device is correct.
  --signing_token
    optional    string    body    **Parameter description**: key value for signature authentication.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  --status
    optional    string    body    **Parameter description**: whether to enable the authentication mode.
    - **ACTIVE**: The authentication is enabled.
    - **INACTIVE**: The authentication is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateDeviceAuthorizer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateDeviceAuthorizer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "authorizer_name": "myTest",
    "cache_enable": false,
    "default_authorizer": false,
    "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
    "signing_enable": true,
    "signing_public_key": "string",
    "signing_token": "string",
    "status": "ACTIVE"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateDeviceAuthorizer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  authorizer_id
    string    **Parameter description**: custom authenticator ID.
  authorizer_name
    string    **Parameter description**: name of a custom authenticator, which must be unique under a tenant.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  func_name
    string    **Parameter description**: function name.
  func_urn
    string    **Parameter description**: function uniform resource name (URN), which uniquely identifies the function. It is the address of the processing function corresponding to the custom authenticator.
  signing_enable
    boolean    **Parameter description**: whether to enable signature authentication (enabled by default). You are advised to enable this function. If this function is enabled, authentication information that does not meet signature requirements will be rejected to reduce invalid function calls.
  signing_token
    string    **Parameter description**: key value for signature authentication.
    **Value**: The value can contain a maximum of 128 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed.
  signing_public_key
    string    **Parameter description**: public secret for signature authentication. Used to check whether the signature information carried by the device is correct.
  default_authorizer
    boolean    **Parameter description**: whether the authentication mode is used by default. The default value is **false**.
  status
    string    **Parameter description**: whether to enable the authentication mode.
    - **ACTIVE**: The authentication is enabled.
    - **INACTIVE**: The authentication is disabled.
  cache_enable
    boolean    **Parameter description**: whether to enable the cache function. The default value is **false**. If this parameter is set to **true** and the device input parameters (username, client ID, password, certificate information, and function URN) remain unchanged, the cache result is directly used when the cache result exists. You are advised to set this parameter to **false** during debugging, set this parameter to **true** during production to avoid frequent function invoking.
  create_time
    string    Time when operations on custom authenticator are performed on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
  update_time
    string    Time when the custom authenticator is updated on the IoT platform. The value is in the format of yyyyMMdd'T'HHmmss'Z', for example, **20151212T121212Z**.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "authorizer_id": "5c90fa7d3c4e4405e8525079",
  "authorizer_name": "myTest",
  "cache_enable": false,
  "create_time": "20231031T070547Z",
  "default_authorizer": false,
  "func_name": "mqtt_auth",
  "func_urn": "urn:fss:cn-north-5:d92d9c5eb8e347b5bb31ecfe5bc0c4e1:function:default:mqtt_auth:latest",
  "signing_enable": true,
  "signing_public_key": "string",
  "signing_token": "string",
  "status": "ACTIVE",
  "update_time": "20231031T070547Z"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
