# InviteAccount

This API is used to send an invitation to another account. The invited account will join your organization as a member account. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/accounts/invite`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations InviteAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations InviteAccount --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations InviteAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
