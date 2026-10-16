# ListBanUrl

This API is used to query blocked URLs. To use this API, submit a service ticket.
- A single tenant can call this API 30 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/content/ban-urls`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --end_time
    optional    integer    query    Query end timestamp, in milliseconds.
  --page_number
    optional    integer    query    Number of the page to be queried. The value ranges from 1 to 65,535. Default value: **1**.
  --page_size
    optional    integer    query    Maximum number of blocked URLs displayed on a page. The value ranges from 1 to 50. **page_size** and **page_number** must be both specified. Default value: **10**.
  --start_time
    optional    integer    query    Query start timestamp, in milliseconds.
  --url
    optional    string    query    Blocked URLs.
```

## Examples

1. Run `hcloud CDN ListBanUrl/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListBanUrl/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_time": 1,
    "page_number": 1,
    "page_size": 1,
    "start_time": 1,
    "url": "value"
  }
}
```

```bash
hcloud CDN ListBanUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ban_urls": [
    {
      "create_time": 1652325740318,
      "modify_time": 1652325740318,
      "type": "static",
      "url": "http://www.example.com/1.txt"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
