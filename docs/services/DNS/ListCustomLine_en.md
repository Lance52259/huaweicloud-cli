# ListCustomLine

This API is used to query a custom line.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/customlines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip
    optional    string    query    IP address range.
  --limit
    optional    integer    query    The number of records returned on each page during pagination query.
    When you query detailed information, the value ranges from **0** to **100**. Commonly used values are **10**, **20**, and **50**, and the default value is **100**.
    When you query the brief information, the value ranges from **0** to **3000**, and the default value is **3000**.
  --line_id
    optional    string    query    Resolution line ID.
  --name
    optional    string    query    Resolution line name.
  --offset
    optional    integer    query    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    
    **Range**: 0 to 2147483647
    
    **Default value**: 0
    
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
  --show_detail
    optional    boolean    query    Whether to query detailed information.
    
    Value options:
    
    - **true** (default): Detailed information is queried.
    - **false**: Detailed information is not queried.
  --status
    optional    string    query    **Definition**
    Resource status.
    **Constraints**
    N/A
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ERROR: Failed
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListCustomLine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListCustomLine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "ip": "value",
    "limit": 1,
    "line_id": "value",
    "name": "value",
    "offset": 1,
    "show_detail": true,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListCustomLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  lines.[N].line_id
    string    Resolution line ID.
  lines.[N].name
    string    Custom line name.
  lines.[N].ip_segments.[N]
    array<string>    IP address range.
  lines.[N].created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  lines.[N].updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  lines.[N].status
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
  lines.[N].description
    string    Custom line description.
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
  "lines": [
    {
      "created_at": "2019-04-10T10:03:17.827",
      "description": "1234",
      "ip_segments": [
        "1.1.1.1-1.1.1.1",
        "1.1.1.2-1.1.1.3"
      ],
      "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
      "name": "customline",
      "status": "ACTIVE",
      "updated_at": "2019-04-10T10:03:57.207"
    }
  ],
  "metadata": {
    "total_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
