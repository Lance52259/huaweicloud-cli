# ListEnvTags

This API is used to query environment tags.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/cmdb/tag/get-env-tag-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --keyword
    optional    string    body    Keyword.
  --page_enable
    optional    boolean    body    Whether pagination is supported.
  --page_number
    optional    integer    body    Number of records on each page.
  --page_size
    optional    integer    body    Current page number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ListEnvTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListEnvTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "business_id": 1,
    "keyword": "value",
    "page_enable": true,
    "page_number": 1,
    "page_size": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ListEnvTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "env_tags": [
    {
      "businessId": 162,
      "creatorId": 2,
      "descp": "this is a tag",
      "envIdList": null,
      "gmt_create": "2022-10-25T02:18:44.000+00:00",
      "gmt_modify": "2022-10-25T02:18:44.000+00:00",
      "id": 72,
      "name": "suzhou-roma-2",
      "uuid": "e9c8f632*********cbfcfa148c0"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
