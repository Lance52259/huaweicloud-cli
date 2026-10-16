# ModifyAccountInfo

This API is used to modify the tenant configuration. Currently, it allows you to enable OBS and SCM authorization.

- Service: CDN (CDN)
- API Version: v2
- Request: `PUT /v1.0/cdn/configuration/account-configs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --obs_agency_status
    optional    string    body    OBS authorization. Enable it when an OBS private bucket is used as the origin server. The value can only be **on**, indicating that OBS authorization is enabled.
  --scm_agency_status
    optional    string    body    SCM authorization. Enable it when an SCM certificate is used to configure HTTPS. The value can only be **on**, indicating that SCM authorization is enabled.
```

## Examples

```bash
hcloud CDN ModifyAccountInfo/v2 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
