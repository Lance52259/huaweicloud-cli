# ListTags

This API is used to query the tag list.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/{{resource_type}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
  --limit
    optional    integer    query    Specifies the number of results on each page.
  --offset
    optional    integer    query    Specifies the number of bytes to skip before starting to read data.
```

## Examples

```bash
hcloud GA ListTags --cli-profile=profileName --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N].key
    string    The tag key.
  tags.[N].values.[N]
    array<string>    The tag value.
  total_count
    integer    Specifies the total number of resources.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc9",
  "tags": [
    {
      "key": "tagKey",
      "values": [
        "tagValue"
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
