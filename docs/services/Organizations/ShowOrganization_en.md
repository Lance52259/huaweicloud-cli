# ShowOrganization

This API is used to get the information about the organization holding the account. It can be called by all accounts in an organization.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud Organizations ShowOrganization --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "organization": {
    "created_at": "2022-08-24T06:31:46Z",
    "id": "o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv",
    "management_account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "management_account_name": "paas_iam_573331",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:organization:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
