# DeleteSecurityProfile

This API is used by an application to delete the security situation awareness configuration of a specific ID.

- Service: IoTDA (IoTDA)
- API Version: v5
- Request: `DELETE /v5/iot/{{project_id}}/security-profiles/{{profile_id}}`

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
  --profile_id
    required    string    path    **Parameter description**: security situation awareness configuration ID, which is allocated by the platform during configuration creation.
    **Value range**: The value can contain a maximum of 24 digits and characters.
```

## Examples

```bash
hcloud IoTDA DeleteSecurityProfile --cli-profile=profileName --project_id=value --profile_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
