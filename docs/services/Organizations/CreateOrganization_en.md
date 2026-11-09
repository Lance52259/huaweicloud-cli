# CreateOrganization

This API is used to create an organization. The account whose user is calling this API automatically becomes the management account of the new organization. This API must be called using the credentials from the account that is to become the new organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud Organizations CreateOrganization --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  organization.id
    string    Unique ID of an organization.
  organization.urn
    string    Uniform resource name of the organization.
  organization.management_account_id
    string    Unique ID of the organization's management account.
  organization.management_account_name
    string    Name of the organization's management account.
  organization.created_at
    string    Time when the organization was created.
```

## Output Examples

### Successful response example (HTTP 201)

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
