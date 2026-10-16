# ListPredefineTags

This API is used to query predefined tags. 

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v1.0/predefine_tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --key
    optional    string    query    Specifies the tag key. Fuzzy search is supported. Key is case insensitive. If the key contains non-URL-safe characters, it must be URL encoded.
  --limit
    optional    integer    query    Specifies the number of records to be queried.
    The value ranges from 1 to 1000. If limit is not specified,10 is used by default. If limit is set to 0, the number of query records is not limited.
  --marker
    optional    string    query    Specifies the paging location (index position).
    The query starts from the next piece of data of the index specified by marker.
    Note:
    You do not need to specify marker when querying the data on the first page. When querying the data on subsequent pages, set marker to the marker value in the response body for querying the data on the previous page. If the returned tags is an empty list, the last page is queried.
  --order_field
    optional    string    query    Specifies the sorting field：
    The field is case sensitive and can be update_time, key, or value.
    You can choose only one of the three values and sort tags based on the value of order_method. The default value of order_field is update_time.
    For example:
    If order_field is set to update_time, keys and values are sorted in ascending order.
    If order_field is set to key, values of update_time are sorted in descending order and value in ascending order.
    If order_field is set to value, values of update_time are sorted in descending order and key in ascending order.
    If order_field is not specified, the default value is update_time.
  --order_method
    optional    string    query    Specifies the sorting method of the order_field field.
    The method is case sensitive and can be:
    asc: ascending order
    desc: descending order
    Only one of the preceding sorting methods can be selected.
    If order_method is not specified, the default value is desc.
  --value
    optional    string    query    Specifies the tag value. Fuzzy search is supported. Value is case insensitive. If the value contains non-URL-safe characters, it must be URL encoded.
```

## Examples

1. Run `hcloud TMS ListPredefineTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS ListPredefineTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "key": "value",
    "limit": 1,
    "marker": "value",
    "order_field": "value",
    "order_method": "value",
    "value": "value"
  }
}
```

```bash
hcloud TMS ListPredefineTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  marker
    string    Specifies the paging location (index position).
  total_count
    integer    Specifies the total number of queried tags.
  tags.[N].key
    string    Key. 
     A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  tags.[N].value
    string    Specifies the tag value.
    A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
  tags.[N].update_time
    string    Specifies the time when the tag is updated. The UTC time is used. 2016-12-09T00:00:00Z
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "marker": "12",
  "tags": [
    {
      "key": "ENV1",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV1"
    },
    {
      "key": "ENV2",
      "update_time": "2017-04-12T14:22:34Z",
      "value": "DEV2"
    }
  ],
  "total_count": 13
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
