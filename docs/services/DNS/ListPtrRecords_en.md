# ListPtrRecords

This API is used to query PTR records of an EIP.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/reverse/floatingips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    optional    string    query    ID of the enterprise project associated with the PTR record. The value contains a maximum of 36 characters.
  --limit
    optional    integer    query    The number of records returned on each page during pagination query.
    
    The value ranges from **0** to **500**.
    
    Commonly used values are **10**, **20**, and **50**, and the default value is **500**.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
    
    This parameter is left blank by default.
  --offset
    optional    integer    query    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    
    **Range**: 0 to 2147483647
    
    **Default value**: 0
    
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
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
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - ERROR: Failed
    
    **Default Value**
    N/A
  --tags
    optional    string    query    Resource tag.
    
    The format is as follows: key1,value1|key2,value2.
    
    Multiple tags are separated by vertical bar (|). The key and value of each tag are separated by comma (,).
```

## Examples

1. Run `hcloud DNS ListPtrRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListPtrRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud DNS ListPtrRecords --cli-profile=profileName --cli-jsonInput=request.json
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
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
  floatingips.[N].id
    string    PTR record ID, which is in {region}:{floatingip_id} format
  floatingips.[N].ptrdname
    string    The zone of the PTR record
  floatingips.[N].description
    string    Descriptions about the PTR record
  floatingips.[N].ttl
    integer    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
  floatingips.[N].address
    string    EIP address.
  floatingips.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - ERROR: Failed
  floatingips.[N].action
    string    Requested operation on the resource. The value can be **CREATE**, **UPDATE**, **DELETE**, or **NONE**. **NONE** indicates that no operation will be performed.
  floatingips.[N].links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  floatingips.[N].links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  floatingips.[N].tags.[N].key
    string    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  floatingips.[N].tags.[N].value
    string    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  floatingips.[N].enterprise_project_id
    string    ID of the enterprise project associated with the PTR record. The value contains a maximum of 36 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "floatingips": [
    {
      "action": "NONE",
      "address": "10.154.52.138",
      "description": "Description for this PTR record",
      "id": "region_id:c5504932-bf23-4171-b655-b87a6bc59334",
      "links": {
        "self": "https://Endpoint/v2/reverse/floatingips/region_id:c5504932-bf23-4171-b655-b87a6bc59334"
      },
      "ptrdname": "www.example.com.",
      "status": "ACTIVE",
      "ttl": 300
    }
  ],
  "links": {
    "next": "https://Endpoint/v2/zones?id=\u0026limit=10\u0026marker=region_id:c5504932-bf23-4171-b655-b87a6bc59334",
    "self": "https://Endpoint/v2/reverse/floatingips"
  },
  "metadata": {
    "total_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
