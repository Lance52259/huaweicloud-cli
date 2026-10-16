# ListLineGroups

This API is used to query the line groups. This API is not available in some regions. To use this API, submit a service ticket.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/linegroups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    The number of records returned on each page during pagination query.
    
    The value ranges from **0** to **500**.
    
    Commonly used values are **10**, **20**, and **50**, and the default value is **500**.
  --line_id
    optional    string    query    Line group ID.
    
    Fuzzy search will work.
  --name
    optional    string    query    Line group name.
    
    Fuzzy search will work.
  --offset
    optional    integer    query    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    
    **Range**: 0 to 2147483647
    
    **Default value**: 0
    
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
```

## Examples

1. Run `hcloud DNS ListLineGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListLineGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "line_id": "value",
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud DNS ListLineGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  linegroups.[N].name
    string    Line group name.
  linegroups.[N].lines.[N]
    array<string>    List of lines contained in a line group (resolution line IDs are used here).
  linegroups.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ERROR: Failed
  linegroups.[N].description
    string    Line group description.
  linegroups.[N].line_id
    string    Line group ID
  linegroups.[N].created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  linegroups.[N].updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "linegroups": [
    {
      "created_at": "2019-07-29T08:41:38.096",
      "description": "123",
      "line_id": "lgroup_ff8080826c33046a016c3ce46a3322cf",
      "lines": [
        "ST",
        "LA"
      ],
      "name": "linegroup",
      "status": "ACTIVE",
      "updated_at": "2019-07-29T08:41:38.610"
    },
    {
      "created_at": "2019-07-29T08:00:25.443",
      "description": "auto create",
      "line_id": "lgroup_4011afa26c33050b016c3cbeaf650f84",
      "lines": [
        "Liantong",
        "Dianxin_Guangdong"
      ],
      "name": "20190729034848812group",
      "status": "ACTIVE",
      "updated_at": "2019-07-29T08:00:26.040"
    }
  ],
  "metadata": {
    "total_count": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
