# ListHandshakes

This API is used to list all the invitations sent by an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/handshakes`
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
hcloud Organizations ListHandshakes --cli-profile=profileName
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
