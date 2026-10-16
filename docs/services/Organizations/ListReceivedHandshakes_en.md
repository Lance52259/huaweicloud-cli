# ListReceivedHandshakes

This API is used to list all the invitations associated with the specified account. It can be called by any account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/received-handshakes`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

```bash
hcloud Organizations ListReceivedHandshakes --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "handshakes": [
    {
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
      "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:handshake:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/h-awjp43m7bz3b8jgy5v61jrfwakt3og8w"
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
