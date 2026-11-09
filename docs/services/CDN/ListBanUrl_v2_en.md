# ListBanUrl

This API is used to query blocked URLs. To use this API, submit a service ticket.
- A single tenant can call this API 30 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `GET /v1.0/cdn/content/ban-urls`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDN ListBanUrl/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN ListBanUrl/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDN ListBanUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of queried records.
  ban_urls.[N].type
    string    Block type.
  ban_urls.[N].url
    string    URL information.
  ban_urls.[N].create_time
    integer    Creation timestamp, in milliseconds.
  ban_urls.[N].modify_time
    integer    Update timestamp, in milliseconds.
```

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
