# UpdateSecurityProfile

This API is used by an application to update the security situation awareness configuration of a specific ID.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `PUT /v5/iot/{{project_id}}/security-profiles/{{profile_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Instance-Id
    optional    string    header    **Parameter description**: instance ID. This parameter is required only when the API is called from the management plane in the physical multi-tenant scenario. Log in to the IoTDA console and choose **Overview** in the navigation pane to check the instance ID.
  --Sp-Auth-Token
    optional    string    header    SP user token. Call the IoBPS service to obtain.
  --profile_id
    required    string    path    **Parameter description**: security situation awareness configuration ID, which is allocated by the platform during configuration creation.
    **Value range**: The value can contain a maximum of 24 digits and characters.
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

1. Run `hcloud IoTDA UpdateSecurityProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IoTDA UpdateSecurityProfile --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "security_level": "value"
  },
  "path": {
    "profile_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTDA UpdateSecurityProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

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
