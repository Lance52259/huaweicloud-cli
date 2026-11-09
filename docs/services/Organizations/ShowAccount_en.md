# ShowAccount

This API is used to get the information about the specified account. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/accounts/{{account_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_id
    required    string    path    Unique ID of an account.
```

## Examples

```bash
hcloud Organizations ShowAccount --cli-profile=profileName --account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  account.id
    string    Unique ID of an account.
  account.urn
    string    Uniform resource name of the account.
  account.join_method
    string    How an account joined an organization.
  account.status
    string    Account status. It can be ACTIVE, SUSPENDED, or PENDING_CLOSURE.
  account.joined_at
    string    Date when an account joined an organization.
  account.name
    string    Account name.
  account.mobile_phone
    string    Phone number.
  account.intl_number_prefix
    string    Phone number prefix.
  account.email
    string    Email address.
  account.description
    string    Description message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account": {
    "description": "string",
    "email": null,
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "intl_number_prefix": "null,",
    "join_method": "invited",
    "joined_at": "2022-08-24T06:41:15Z",
    "mobile_phone": "null,",
    "name": "paas_iam_573331",
    "status": "active",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
