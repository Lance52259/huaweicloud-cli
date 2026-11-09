# ListHandshakes

This API is used to list all the invitations sent by an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/handshakes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

```bash
hcloud Organizations ListHandshakes --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  handshakes.[N].id
    string    Unique ID of an invitation (handshake). The originating account creates the ID when initiating the invitation (handshake).
  handshakes.[N].urn
    string    Uniform resource name of the invitation (handshake).
  handshakes.[N].updated_at
    string    Date and time when an invitation (handshake) request was accepted, canceled, declined, or expired.
  handshakes.[N].created_at
    string    Date and time when an invitation (handshake) request was made.
  handshakes.[N].expired_at
    string    Date and time when an invitation (handshake) request was expired.
  handshakes.[N].management_account_id
    string    Unique ID of the organization's management account.
  handshakes.[N].management_account_name
    string    Name of the organization's management account.
  handshakes.[N].organization_id
    string    Unique ID of an organization.
  handshakes.[N].notes
    string    Additional information that you want to include in the email to the recipient account owner.
  handshakes.[N].target.type
    string    Target type. It can be account or email.
  handshakes.[N].target.entity
    string    If you choose type:account, you must provide the account ID. If you choose type:email, you must specify the email address that is associated with the account.
  handshakes.[N].status
    string    Current state of the invitation (handshake). It can be pending, accepted, cancelled, declined, or expired.
  page_info.next_marker
    string    Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this until the next_marker response element comes back as null.
  page_info.current_count
    integer    Number of items returned on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "handshakes": [
    {
      "created_at": "2022-09-23T07:38:15Z",
      "id": "h-2tnfkrhe64qokwripd2kqrhd7d3079u5",
      "management_account_id": "0a6d25d23900d45c0faac010e0fb4de0",
      "management_account_name": "paas_iam_573331",
      "notes": "test-notes",
      "organization_id": "o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv",
      "status": "cancelled",
      "target": {
        "entity": "644c579bea6d473e8ce386e0e8ec449d",
        "type": "account"
      },
      "updated_at": "2022-09-23T07:38:15Z",
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
