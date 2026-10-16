# ListPublicZoneLines

This API is used to query all resolution lines of a public zone after adding a record set to the zone.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/zones/{{zone_id}}/lines`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --zone_id
    required    string    path    **Definition**
    Zone ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    0 to 2147483647
    **Default Value**
    0
```

## Examples

```bash
hcloud DNS ListPublicZoneLines --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  lines.[N].line
    string    **Definition**
    Line ID
    **Range**
    N/A
  lines.[N].line_name
    string    **Definition**
    Line name
    **Range**
    N/A
  lines.[N].create_time
    string    **Definition**
    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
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
      "create_time": "2016-11-17T12:03:17.827",
      "line": "default_view",
      "line_name": null
    },
    {
      "create_time": "2019-04-10T12:03:17.827",
      "line": "custom_2ce45ef669fc87870169fcbada7a0007",
      "line_name": "customline"
    },
    {
      "create_time": "2019-07-29T08:41:38.096",
      "line": "lgroup_ff8080826c33046a016c3ce46a3322cf",
      "line_name": "linegroup"
    }
  ],
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/lines?limit=10\u0026offset=0"
  },
  "metadata": {
    "total_count": 3
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
