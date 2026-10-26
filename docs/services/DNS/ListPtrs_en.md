# ListPtrs

This API is used to query PTR records of an EIP.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/ptrs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    ID of the enterprise project associated with the PTR record. The value can contain a maximum of 36 characters.
  --limit
    optional    integer    query    The number of records returned on each page during pagination query.
    The value ranges from **0** to **500**.
    Commonly used values are **10**, **20**, and **50**. The default value is **500**.
  --marker
    optional    string    query    Start resource ID at the beginning for pagination query. If the parameter is left blank, only resources on the first page are queried.
    It is left blank by default.
  --offset
    optional    integer    query    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Range**: 0 to 2147483647
    **Default value**: 0
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
  --resource_type
    optional    string    query    EIP type.
    
    Value options:
    **publicip**: EIP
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListPtrs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListPtrs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "resource_type": "value",
    "status": "value",
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListPtrs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  floatingips.[N].ptrdnames.[N]
    array<string>    List of domain names of the PTR record. A maximum of 10 domain names are allowed.
  floatingips.[N].id
    string    PTR record ID
  floatingips.[N].publicip.region
    string    Region to which the EIP belongs
  floatingips.[N].publicip.id
    string    EIP ID
  floatingips.[N].publicip.address
    string    EIP
  floatingips.[N].description
    string    Descriptions about the PTR record
  floatingips.[N].ttl
    integer    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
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
  floatingips.[N].enterprise_project_id
    string    ID of the enterprise project associated with the PTR record. The value can contain a maximum of 36 characters.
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "floatingips": [
    {
      "enterprise_project_id": 0,
      "id": "9a175b97889f2f3501889fa3a8a66ed0",
      "links": {
        "self": "https://Endpoint/v2.1/ptrs/9a175b97889f2f3501889fa3a8a66ed0"
      },
      "ptrdnames": [
        "www.example.com.",
        "mail.example.com."
      ],
      "publicip": {
        "address": "215.255.1.80",
        "id": "a1645603-9814-44f9-ba19-1c565af9eb81",
        "region": "xxx"
      },
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "ttl": 300
    }
  ],
  "links": {
    "self": "https://Endpoint/v2.1/ptrs"
  },
  "metadata": {
    "total_count": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
