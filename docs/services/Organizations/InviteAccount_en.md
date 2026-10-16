# InviteAccount

This API is used to send an invitation to another account. The invited account will join your organization as a member account. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/accounts/invite`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --notes
    required    string    body    Additional information that you want to include in the email to the recipient account owner.
  --target.entity
    required    string    body    If you choose type:account, you must provide the account ID. If you choose type:email, you must specify the email address that is associated with the account.
  --target.type
    required    string    body    Target type. It can be account or email.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. Run `hcloud Organizations InviteAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations InviteAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "notes": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "target": {
      "entity": "value",
      "type": "value"
    }
  }
}
```

```bash
hcloud Organizations InviteAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "handshake": {
    "created_at": "2022-08-25T08:11:20Z",
    "expired_at": "2022-09-08T08:11:20Z",
    "id": "h-awjp43m7bz3b8jgy5v61jrfwakt3og8w",
    "management_account_id": "0a6d25d23900d45c0faac010e0fb4de0",
    "management_account_name": "paas_iam_573331",
    "notes": "test-notes",
    "organization_id": "o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv",
    "status": "pending",
    "target": {
      "entity": "05c734152f00d4200f2bc0179ac6c5e0",
      "type": "account"
    },
    "updated_at": "2022-08-25T08:11:53Z",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:policy:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/service_control_policy/p-b4wpejd02o66g0pvfinvsatp4t9krfum"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
