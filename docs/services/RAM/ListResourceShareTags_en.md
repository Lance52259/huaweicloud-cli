# ListResourceShareTags

This API is used to query the list of tags used by resource shares.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/resource-shares/tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --limit
    optional    integer    query    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    query    Page marker.
```

## Examples

```bash
hcloud RAM ListResourceShareTags --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    Identifier or name of the tag key. You can set the tag value to an empty string, but cannot set it to null.
  tags.[N].values.[N]
    array<string>    Value. Each value can contain a maximum of 255 characters. The character set is not verified.
  page_info.previous_marker
    string    Marker of the previous page.
  page_info.next_marker
    string    Marker of the next page.
  page_info.current_count
    integer    Number of pages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "tags": [
    {
      "key": "string",
      "values": [
        "string"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
