# ListTagValues

This API is used to query all tag values by tag key in a specified region.

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v1.0/tag-values`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --key
    required    string    query    Specifies the tag key
  --limit
    optional    integer    query    Specifies the number of records to be queried, which is **200** by default. The maximum value is **200** and the minimum value is **1**.
  --marker
    optional    string    query    Specifies the paging location marker (index position).  The query starts from the next piece of data of the index specified by **marker**.  Note: You do not need to specify this parameter when you query the data on the first page.  When you query the data on subsequent pages, set this parameter to the **marker** value returned in the response body for the previous query.  If the returned **next_marker** is empty, the last page is queried.
  --region_id
    optional    string    query    Specifies the region ID.
```

## Examples

1. Run `hcloud TMS ListTagValues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS ListTagValues --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "key": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud TMS ListTagValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  values.[N]
    array<string>    Specifies tag values queried.
  page_info.next_marker
    string    Specifies the paging location marker (index position).
  page_info.current_count
    integer    Specifies the number of tag keys on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": [
    {
      "current_count": 10,
      "next_marker": "xxxxx"
    }
  ],
  "values": [
    "ENV1",
    "ENV2"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
