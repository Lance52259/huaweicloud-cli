# ShowConfig

After the Agent installed on a source server is started, it calls this API to obtain configuration information.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/config`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SMS ShowConfig --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config.{*}
    string    mainRegion, obs_domain, disktype, process_and_it, and information added.
  regions.[N].{*}
    string    The Agent configuration information in a single region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config": {
    "disktype": "SATA",
    "mainRegion": "region_name"
  },
  "regions": [
    {
      "project_name": "project_name",
      "region_name": "region_name"
    },
    {
      "project_name": "project_name",
      "region_name": "region_name"
    }
  ]
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
