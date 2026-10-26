# ListPrivateZones

This API is used to query information about a private zone. The information includes the domain name, zone ID, status, number of record sets, enterprise project, tags, TTL, creation time, modification time, and description.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/zones`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --type
    required    string    query    **Definition**
    Zone type
    **Constraints**
    N/A
    **Range**
    **private**: Private zone
    **Default Value**
    N/A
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
    0 to 2147483647
    **Default Value**
    0
  --router_id
    optional    string    query    **Definition**
    ID of the associated VPC
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
    The status of the private zone.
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
    The tags of the private zone, including the tag keys and tag values.
    Format: key1,value1|key2,value2.
    **Constraints**
    - Multiple tags are separated by vertical bars (|). The key and value of each tag are separated by a comma (,).
    -  The AND operator is used to filter tags.
    - An exact match will be used. - If the tag value starts with **&ast**, fuzzy matching will work for the string following **&ast**.
    
    **Range**
    A maximum of 20 tags can be queried.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListPrivateZones --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListPrivateZones --skeleton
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
    "router_id": "value",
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
hcloud DNS ListPrivateZones --cli-profile=profileName --cli-jsonInput=request.json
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
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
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
    **private**: Private zone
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
    The status of the private zone.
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
  zones.[N].proxy_pattern
    string    **Definition**
    Status of the recursive resolution proxy mode for subdomain names of private zones
    **Range**
    - **AUTHORITY**: The recursive resolution proxy is disabled for the zone.
    - **RECURSIVE**: The recursive resolution proxy is enabled for the zone.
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
  zones.[N].routers.[N].status
    string    **Definition**
    The status of the associated VPC.
    **Range**
    N/A
  zones.[N].routers.[N].router_id
    string    **Definition**
    ID of the associated VPC
    **Range**
    N/A
  zones.[N].routers.[N].router_region
    string    **Definition**
    Region where the associated VPC is located
    **Range**
    N/A
  zones.[N].enterprise_project_id
    string    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "next": "https://Endpoint/v2/zones?type=private\u0026limit=10\u0026marker=ff8080825b8fc86c015b94bc6f8712c3",
    "self": "https://Endpoint/v2/zones?type=private\u0026limit=10"
  },
  "metadata": {
    "total_count": 2
  },
  "zones": [
    {
      "created_at": "2017-04-22T08:17:08.997",
      "description": "This is an example zone.",
      "email": "xx@example.com",
      "enterprise_project_id": 0,
      "id": "ff8080825b8fc86c015b94bc6f8712c3",
      "links": {
        "self": "https://Endpoint/v2/zones/ff8080825b8fc86c015b94bc6f8712c3"
      },
      "masters": [],
      "name": "example.com.",
      "pool_id": "ff8080825ab738f4015ab7513298010e",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "proxy_pattern": "AUTHORITY",
      "record_num": 2,
      "routers": [
        {
          "router_id": "19664294-0bf6-4271-ad3a-94b8c79c6558",
          "router_region": "xx",
          "status": "ACTIVE"
        },
        {
          "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
          "router_region": "xx",
          "status": "ACTIVE"
        }
      ],
      "serial": 0,
      "status": "ACTIVE",
      "tags": [],
      "ttl": 300,
      "updated_at": "2017-04-22T08:17:09.997",
      "zone_type": "private"
    },
    {
      "created_at": "2017-04-22T08:17:08.997",
      "description": "This is an example zone.",
      "email": "xx@example.org",
      "enterprise_project_id": 0,
      "id": "ff8080825b95142f015b951f87280029",
      "links": {
        "self": "https://Endpoint/v2/zones/ff8080825b95142f015b951f87280029"
      },
      "masters": [],
      "name": "example.org.",
      "pool_id": "ff8080825ab738f4015ab7513298010e",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "proxy_pattern": "AUTHORITY",
      "record_num": 2,
      "routers": [
        {
          "router_id": "19664294-0bf6-4271-ad3a-94b8c79c6558",
          "router_region": "xx",
          "status": "ACTIVE"
        },
        {
          "router_id": "f0791650-db8c-4a20-8a44-a06c6e24b15b",
          "router_region": "xx",
          "status": "ACTIVE"
        }
      ],
      "serial": 0,
      "status": "ACTIVE",
      "tags": [],
      "ttl": 300,
      "updated_at": "2017-04-22T08:17:09.997",
      "zone_type": "private"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
