# CreateSecurityProfile

#### API description
This API is used by an application to create a security situation awareness configuration.
#### Constraints
#### Supported items:

| Configuration Item | Default Alarm Severity | Default Security Level | Device Dimension | Platform Detection/Device Reporting | Configuration Structure | Description |
| :------------------ | :----------- | :--------------- | :------- | :---------------- | :----------------- | :-----------|
| DEVICE_MEMORY_CHECK | CRITICAL | ADVANCE_SECURITY | Yes | Device Reporting | [{"key":"memory_threshold","value":80},{"key":"report_period","value":1}] | Device memory leak detection. **report_period**: reporting period (hour), ranging from 1 to 24. **memory_threshold**: memory detection threshold (%), ranging from 1 to 100. |
| DEVICE_PORT_CHECK | CRITICAL | ADVANCE_SECURITY | Yes | Device reporting | [{"key":"safety_ports","value":[80,8080]},{"key":"report_period","value":1}] | Device abnormal port detection. **report_period**: reporting period (hour), ranging from 1 to 24. **safety_ports**: security port whitelist, array, ranging from 1 to 65535. |
| DEVICE_CPU_USAGE_CHECK | CRITICAL | ADVANCE_SECURITY | Yes | Device reporting | [{"key":"cpu_usage_threshold","value":80},{"key":"report_period","value":1}] | Device CPU usage detection. **report_period**: reporting period (hour), ranging from 1 to 24. **cpu_usage_threshold**: CPU usage detection threshold (%), ranging from 1 to 100. |
| DEVICE_DISK_SPACE_CHECK | CRITICAL | ADVANCE_SECURITY | Yes | Device reporting | [{"key":"disk_space_threshold","value":80},{"key":"report_period","value":1}] | Device disk usage detection. **report_period**: reporting period (hour), ranging from 1 to 24. **disk_space_threshold**: disk usage detection threshold (%), ranging from 1 to 100. |
| DEVICE_BATTERY_PERCENTAGE_CHECK | CRITICAL | ADVANCE_SECURITY | Yes | Device reporting | [{"key":"battery_percentage_threshold","value":20},{"key":"report_period","value":1}] | Device battery level detection. **report_period**: reporting period (hour), ranging from 1 to 24. **battery_percentage_threshold**: battery level detection threshold (%), ranging from 1 to 100. |
| DEVICE_LOGIN_LOCAL_CHECK | MINOR | BASIC_SECURITY | Yes | Device reporting | N/A | Device local login detection. |
| DEVICE_MALICIOUS_IP_CHECK | MINOR | BASIC_SECURITY | Yes | Device reporting | {"key":"safety_ips","value":["192.168.0.0/16"]} | Device malicious IP address detection. |
| DEVICE_LOGIN_BRUTE_FORCE_CHECK | MINOR | BASIC_SECURITY | Yes | Device reporting | N/A | Device brute-force attack login detection. |
| DEVICE_FILE_TAMPER_CHECK | MINOR | BASIC_SECURITY | Yes | Device reporting | N/A | Device local file tampering detection. |
| INSECURE_TLS_PROTOCOL_CHECK | MAJOR | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Detection of device access using insecure TLS protocols. |
| INSECURE_CIPHER_SUITE_CHECK | MAJOR | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Detection of device access using insecure TLS cipher suites. |
| CONNECT_MULTIPLE_TIMES_CHECK | CRITICAL | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Detection of multiple connection setups by a device within a specified period. |
| SECRET_COMPLEXITY_CHECK | MAJOR | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Device weak password detection. |
| TLS_CONNECT_CHECK | MINOR | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Detection of device communications using TLS. |
| DEVICE_AUTH_FAIL_CHECK | CRITICAL | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Device authentication failure detection. |
| DEVICE_OFFLINE_CHECK | CRITICAL | ULTIMATE_SECURITY | Yes | Platform detection | N/A | Device abnormal disconnection detection. |

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `POST /v5/iot/{{project_id}}/security-profiles`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --security_type
    required    string    body    Security situation awareness configuration type.
  --alarm_level
    optional    string    body    Severity of a security situation awareness alarm. Options: **CRITICAL**, **MAJOR**, and **MINOR**.
  --enable
    optional    boolean    body    Whether security situation awareness is enabled.
  --profile.[N].key
    optional    string    body    Name of the security situation awareness item.
  --profile.[N].value
    optional    object    body    Configuration value of the security situation awareness item. For details about the data format, see the description of the API for creating security situation awareness.
  --profile_targets.target_ids.[N]
    optional    array<string>    body    List of bound object IDs. When **target_type** is set to **PRODUCT**, the product ID can be duplicate in different resource spaces. The value of **target_id** is in the format of *Resource space ID*:*Product ID*. The resource space ID and product ID are combined using a colon (:).
  --profile_targets.target_type
    optional    string    body    Object bound to the security situation awareness configuration. Currently, only the product level is supported, and only the device-level security situation awareness items take effect.
  --security_level
    optional    string    body    Security risk level of the security situation awareness item. Options: **BASIC_SECURITY** (basic), **ADVANCE_SECURITY** (advanced), and **ULTIMATE_SECURITY** (ultimate).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IoTDA CreateSecurityProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA CreateSecurityProfile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_level": "value",
    "enable": true,
    "profile": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "profile_targets": {
      "target_ids": [
        {}
      ],
      "target_type": "value"
    },
    "security_level": "value",
    "security_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IoTDA CreateSecurityProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  profile_id
    string    Security situation awareness configuration ID.
  security_type
    string    Security situation awareness configuration type.
  alarm_level
    string    Severity of a security situation awareness alarm. Options: **CRITICAL**, **MAJOR**, and **MINOR**.
  security_level
    string    Security risk level of the security situation awareness item. Options: **BASIC_SECURITY** (basic), **ADVANCE_SECURITY** (advanced), and **ULTIMATE_SECURITY** (ultimate).
  enable
    boolean    Whether security situation awareness is enabled.
  profile.[N].key
    string    Name of the security situation awareness item.
  profile.[N].value
    object    Configuration value of the security situation awareness item. For details about the data format, see the description of the API for creating security situation awareness.
  profile_targets.target_type
    string    Object bound to the security situation awareness configuration. Currently, only the product level is supported, and only the device-level security situation awareness items take effect.
  profile_targets.target_ids.[N]
    array<string>    List of bound object IDs. When **target_type** is set to **PRODUCT**, the product ID can be duplicate in different resource spaces. The value of **target_id** is in the format of *Resource space ID*:*Product ID*. The resource space ID and product ID are combined using a colon (:).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "alarm_level": "CRITICAL",
  "enable": true,
  "profile": [
    {
      "key": "memory_threshold",
      "value": 80
    }
  ],
  "profile_id": "04ed32dc1b0025b52fe3c01a27c2babc",
  "profile_targets": {
    "target_ids": [
      "1d7616926636486cb05120018018cafc:67443bd4ad7db3647deb4f7a"
    ],
    "target_type": "PRODUCT"
  },
  "security_level": "BASIC_SECURITY",
  "security_type": "DEVICE_MEMORY_CHECK"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
