# ListPublicZones

This API is used to query information about all public zones. The information includes the domain name, zone ID, status, number of record sets, enterprise project, tags, TTL, creation time, modification time, and description.

**[Public zones are global resources. You need to select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. You need to select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET 01 /v2/zones`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    optional    string    query    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Constraints**
    N/A
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
    **Default Value**
    0
  --id
    optional    string    query    **Definition**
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
  --marker
    optional    string    query    **Definition**
    The resource ID from which the next page of data should begin in pagination query.
    - When querying the first page, leave this parameter empty.
    - When querying the next page, set this parameter to the ID of the last resource on the previous page.
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --name
    optional    string    query    **Definition**
    Zone.
    A fuzzy search will be used by default.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    If **marker** is not left blank, the query starts from the resource specified by **marker** and the offset does not take effect.
    **Range**
    **0** to **2147483647**
    **Default Value**
    0
  --search_mode
    optional    string    query    **Definition**
    Search mode
    **Constraints**
    N/A
    **Range**
    - **like**: fuzzy search
    - **equal**: exact search
    
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    The sorting method of zones query results.
    **Constraints**
    N/A
    **Range**
    - **desc**: descending order
    - **asc**: ascending order
    
    **Default Value**
    desc
  --sort_key
    optional    string    query    **Definition**
    The sorting field of zone query results.
    **Constraints**
    N/A
    **Range**
    - **name**: domain name
    - **created_at**: creation time
    - **updated_at**: update time
    
    **Default Value**
    created_at
  --status
    optional    string    query    **Definition**
    The status of the public zone.
    **Constraints**
    N/A
    **Range**
    - **ACTIVE**: The zone is normal.
    - **PENDING_CREATE**: The zone is being created.
    - **PENDING_UPDATE**: The zone is being updated.
    - **PENDING_DELETE**: The zone is being deleted.
    - **PENDING_FREEZE**: The zone is being frozen.
    - **FREEZE**: The zone is frozen.
    - **ILLEGAL**: The zone is frozen due to abuse.
    - **POLICE**: The zone is frozen due to security reasons.
    - **PENDING_DISABLE**: The zone is being disabled.
    - **DISABLE**: The zone is disabled.
    - **ERROR**: The zone failed to be created.
    
    **Default Value**
    N/A
  --tags
    optional    string    query    **Definition**
    The tags of the public zone, including the tag keys and tag values.
    Format: key1,value1|key2,value2.
    **Constraints**
    - Multiple tags are separated by vertical bars (|). The key and value of each tag are separated by a comma (,).
    -  The AND operator is used to filter tags.
    - An exact match will be used. - If the tag value starts with **&ast**, fuzzy matching will work for the string following **&ast**.
    
    **Range**
    A maximum of 20 tags can be queried.
    **Default Value**
    N/A
  --type
    optional    string    query    **Definition**
    Zone type
    **Constraints**
    N/A
    **Range**
    **public**: Public zone
    **Default Value**
    **public**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListPublicZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListPublicZones --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "search_mode": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListPublicZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
  zones.[N].id
    string    **Definition**
    Zone ID, which is a UUID used to identify the zone
    **Range**
    N/A
  zones.[N].name
    string    **Definition**
    The domain name.
    **Range**
    Enter multiple labels separated by periods (.). Use only letters, digits, and hyphens (-). Do not start or end with a hyphen (-). Max label length: 63 characters. Max total: 254 characters.
  zones.[N].description
    string    **Definition**
    The description of the zone.
    **Range**
    The value can contain a maximum of 255 characters.
  zones.[N].email
    string    **Definition**
    Email address of the administrator who manages the zone. The email address is used to generate the SOA record set of the zone.
    **Range**
    N/A
  zones.[N].zone_type
    string    **Definition**
    Zone type
    **Range**
    **public**: Public zone
  zones.[N].ttl
    integer    **Definition**
    The TTL specified in the SOA record in the zone. It is measured in seconds.
    **Range**
    **1** to **2147483647**
  zones.[N].serial
    integer    **Definition**
    Sequence number used to identify zone file changes in the SOA record set of the zone. The sequence number is used for synchronization between the primary and secondary nodes.
    **Range**
    N/A
  zones.[N].status
    string    **Definition**
    The status of the public zone.
    **Range**
    - **ACTIVE**: The zone is normal.
    - **PENDING_CREATE**: The zone is being created.
    - **PENDING_UPDATE**: The zone is being updated.
    - **PENDING_DELETE**: The zone is being deleted.
    - **PENDING_FREEZE**: The zone is being frozen.
    - **FREEZE**: The zone is frozen.
    - **ILLEGAL**: The zone is frozen due to abuse.
    - **POLICE**: The zone is frozen due to security reasons.
    - **PENDING_DISABLE**: The zone is being disabled.
    - **DISABLE**: The zone is disabled.
    - **ERROR**: The zone failed to be created.
  zones.[N].record_num
    integer    **Definition**
    Number of record sets for the zone
    **Range**
    N/A
  zones.[N].pool_id
    string    **Definition**
    Pool ID of the zone, which is assigned by the system
    **Range**
    N/A
  zones.[N].project_id
    string    **Definition**
    Project ID of the zone
    **Range**
    N/A
  zones.[N].created_at
    string    **Definition**
    The time when the zone was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  zones.[N].updated_at
    string    **Definition**
    The time when the zone was last modified.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  zones.[N].links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  zones.[N].links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  zones.[N].tags.[N].key
    string    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  zones.[N].tags.[N].value
    string    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  zones.[N].masters.[N]
    array<string>    **Definition**
    Primary DNS servers, from which the secondary DNS servers get DNS information
    **Range**
    N/A
  zones.[N].enterprise_project_id
    string    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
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
  "links": {
    "next": "https://Endpoint/v2/zones?type=public\u0026limit=10\u0026marker=2c9eb155587194ec01587224c9f90149",
    "self": "https://Endpoint/v2/zones?type=public\u0026limit=10"
  },
  "metadata": {
    "total_count": 2
  },
  "zones": [
    {
      "created_at": "2016-11-17T11:56:03.439",
      "description": "This is an example zone.",
      "email": "xx@example.com",
      "id": "2c9eb155587194ec01587224c9f90149",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149"
      },
      "masters": [],
      "name": "example.com.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "ACTIVE",
      "ttl": 300,
      "updated_at": "2016-11-17T11:56:05.528",
      "zone_type": "public"
    },
    {
      "created_at": "2016-11-17T12:01:17.996",
      "description": "This is an example zone.",
      "email": "xx@example.org",
      "id": "2c9eb155587228570158722996c50001",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587228570158722996c50001"
      },
      "masters": [],
      "name": "example.org.",
      "pool_id": "00000000570e54ee01570e9939b20019",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "record_num": 2,
      "serial": 0,
      "status": "PENDING_CREATE",
      "ttl": 300,
      "updated_at": "2016-11-17T12:01:18.528",
      "zone_type": "public"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
