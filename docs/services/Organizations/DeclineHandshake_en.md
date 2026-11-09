# DeclineHandshake

This API is used to decline an invitation to join an organization. This sets the invitation state to Declined and deactivates the invitation. This API can be called only from the account that received the invitation. The invitation initiator cannot re-activate a declined invitation but can re-initiate a new invitation.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/received-handshakes/{{handshake_id}}/decline`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --handshake_id
    required    string    path    Unique ID of an invitation. The originating account creates the ID when initiating the invitation.
```

## Examples

```bash
hcloud Organizations DeclineHandshake --cli-profile=profileName --handshake_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  handshake.id
    string    Unique ID of an invitation (handshake). The originating account creates the ID when initiating the invitation (handshake).
  handshake.urn
    string    Uniform resource name of the invitation (handshake).
  handshake.updated_at
    string    Date and time when an invitation (handshake) request was accepted, canceled, declined, or expired.
  handshake.created_at
    string    Date and time when an invitation (handshake) request was made.
  handshake.expired_at
    string    Date and time when an invitation (handshake) request was expired.
  handshake.management_account_id
    string    Unique ID of the organization's management account.
  handshake.management_account_name
    string    Name of the organization's management account.
  handshake.organization_id
    string    Unique ID of an organization.
  handshake.notes
    string    Additional information that you want to include in the email to the recipient account owner.
  handshake.target.type
    string    Target type. It can be account or email.
  handshake.target.entity
    string    If you choose type:account, you must provide the account ID. If you choose type:email, you must specify the email address that is associated with the account.
  handshake.status
    string    Current state of the invitation (handshake). It can be pending, accepted, cancelled, declined, or expired.
```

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
    "status": "declined",
    "target": {
      "entity": "05c734152f00d4200f2bc0179ac6c5e0",
      "type": "account"
    },
    "updated_at": "2022-08-25T08:11:53Z",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:handshake:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/h-awjp43m7bz3b8jgy5v61jrfwakt3og8w"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
