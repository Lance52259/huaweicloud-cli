# AcceptResourceShareInvitation

This API is used to accept a resource sharing invitation from other accounts.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-share-invitations/{{resource_share_invitation_id}}/accept`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_invitation_id
    required    string    path    ID of the resource sharing invitation.
```

## Examples

```bash
hcloud RAM AcceptResourceShareInvitation --cli-profile=profileName --resource_share_invitation_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_share_invitation.receiver_account_id
    string    ID of the account that receives the resource sharing invitation.
  resource_share_invitation.resource_share_id
    string    ID of the resource share.
  resource_share_invitation.resource_share_name
    string    Name of the resource share.
  resource_share_invitation.resource_share_invitation_id
    string    ID of the resource sharing invitation.
  resource_share_invitation.sender_account_id
    string    ID of the account that sends a resource sharing invitation.
  resource_share_invitation.status
    string    Status of the resource sharing invitation.
  resource_share_invitation.created_at
    string    Time when the invitation was created.
  resource_share_invitation.updated_at
    string    Time when the invitation was last updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_share_invitation": {
    "created_at": "2022-08-22T12:28:26.631Z",
    "receiver_account_id": "string",
    "resource_share_id": "string",
    "resource_share_invitation_id": "string",
    "resource_share_name": "string",
    "sender_account_id": "string",
    "status": "string",
    "updated_at": "2022-08-22T12:28:26.631Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
