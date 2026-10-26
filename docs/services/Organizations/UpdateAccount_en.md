# UpdateAccount

This API is used to update an account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `PATCH /v1/organizations/accounts/{{account_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_id
    required    string    path    Unique ID of an account.
  --description
    optional    string    body    Description message.
```

## Examples

```bash
hcloud Organizations UpdateAccount --cli-profile=profileName --account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account": {
    "description": "string",
    "id": "05261f923e80d3890f33c0056e9b3f80",
    "join_method": "invited",
    "joined_at": "2022-08-24T06:41:15Z",
    "name": "paas_iam_573331",
    "status": "active",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:account:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/05261f923e80d3890f33c0056e9b3f80"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
