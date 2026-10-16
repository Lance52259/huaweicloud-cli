# ShowSecurityProfile

This API is used by an application to query the details about the security situation awareness configuration of a specific ID.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `GET /v5/iot/{{project_id}}/security-profiles/{{profile_id}}`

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
```

## Examples

```bash
hcloud IoTDA ShowSecurityProfile --cli-profile=profileName --project_id=value --profile_id=value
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
