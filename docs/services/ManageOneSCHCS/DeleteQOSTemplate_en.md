# DeleteQOSTemplate

Deleting a QoS Specification.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `DELETE /rest/orchestration/v3.0/fcvpc/qostemplates/{{qos_template_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --qos_template_id
    required    string    path    Indicates the QoS specification ID.
```

## Examples

```bash
hcloud ManageOneSCHCS DeleteQOSTemplate --cli-profile=profileName --qos_template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
