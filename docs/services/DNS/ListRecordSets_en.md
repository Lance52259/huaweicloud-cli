# ListRecordSets

This API is used to query the record set information, including the domain name, ID, status, zone, record value, tag, TTL, creation time, modification time, and description.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/recordsets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    optional    string    query    **Definition**
    ID of the record set to be queried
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
    Name of the record set to be queried.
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
  --records
    optional    string    query    **Definition**
    The value of the record set to be queried.
    A fuzzy search will be used by default.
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
    Sorting mode of the query results
    **Constraints**
    N/A
    **Range**
    - **desc**: descending order
    - **asc**: ascending order
    
    **Default Value**
    This parameter is left blank by default, indicating that the query results are not sorted.
  --sort_key
    optional    string    query    **Definition**
    Sorting field of the query results
    **Constraints**
    N/A
    **Range**
    - **name**: record set name
    - **type**: record set type
    
    **Default Value**
    This parameter is left blank by default, indicating that the query results are not sorted.
  --status
    optional    string    query    **Definition**
    The status of the record set.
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
    The tags of the record set, including the tag keys and tag values.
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
    Record set type.
    **Constraints**
    N/A
    **Range**
    - A: maps a domain name to specified IPv4 addresses.
    - AAAA: maps a domain name to specified IPv6 addresses.
    - MX: maps domain names to email servers.
    - CNAME: maps one domain name to another domain name or multiple domain names to one domain name.
    - TXT: stores text-based information associated with a domain name.
    - SRV: records the services provided by servers.
    - NS: specifies the authoritative DNS server of a domain name.
    - SOA: provides basic information about domain names and details about authoritative servers.
    - CAA: specifies the CA that issues HTTPS certificates for a domain name to prevent incorrect certificate issuing. It only applies to public domain name resolution.
    - PTR: maps an IP address back to a domain name. It only applies to private domain name resolution.
    
    **Default Value**
    N/A
  --zone_type
    optional    string    query    **Definition**
    Type of the zone to which the record set belongs.
    **Constraints**
    N/A
    **Range**
    - **public**: Public zone record sets are queried. 
    - **private**: Private zone record sets are queried. 
    
    **Default Value**
    **public**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListRecordSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListRecordSets --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "offset": 1,
    "records": "value",
    "search_mode": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value",
    "type": "value",
    "zone_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListRecordSets --cli-profile=profileName --cli-jsonInput=request.json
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
  recordsets.[N].id
    string    **Definition**
    Record set ID
    **Range**
    N/A
  recordsets.[N].name
    string    **Definition**
    Record set name
    **Range**
    N/A
  recordsets.[N].description
    string    **Definition**
    The description of the record set.
    **Range**
    The value can contain a maximum of 255 characters.
  recordsets.[N].zone_id
    string    **Definition**
    Zone ID of the record set
    **Range**
    N/A
  recordsets.[N].zone_name
    string    **Definition**
    Zone name of the record set
    **Range**
    N/A
  recordsets.[N].type
    string    **Definition**
    Record set type.
    **Range**
    - A: maps a domain name to specified IPv4 addresses.
    - AAAA: maps a domain name to specified IPv6 addresses.
    - MX: maps domain names to email servers.
    - CNAME: maps one domain name to another domain name or multiple domain names to one domain name.
    - TXT: stores text-based information associated with a domain name.
    - SRV: records the services provided by servers.
    - NS: specifies the authoritative DNS server of a domain name.
    - SOA: provides basic information about domain names and details about authoritative servers.
    - CAA: specifies the CA that issues HTTPS certificates for a domain name to prevent incorrect certificate issuing. It only applies to public domain name resolution.
    - PTR: maps an IP address back to a domain name. It only applies to private domain name resolution.
  recordsets.[N].ttl
    integer    **Definition**
    Record set caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
    **Range**
    **1** to **2147483647**
  recordsets.[N].records.[N]
    array<string>    **Definition**
    Record set value
    **Range**
    N/A
  recordsets.[N].create_at
    string    **Definition**
    The time when the record set was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  recordsets.[N].update_at
    string    **Definition**
    The time when the record set was last modified.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  recordsets.[N].status
    string    **Definition**
    The status of the record set.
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
  recordsets.[N].default
    boolean    **Definition**
    Whether the record set is created by default. A default record set cannot be deleted.
    **Range**
    N/A
  recordsets.[N].project_id
    string    **Definition**
    ID of the project to which the record set belongs
    **Range**
    N/A
  recordsets.[N].links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  recordsets.[N].links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  recordsets.[N].tags.[N].key
    string    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  recordsets.[N].tags.[N].value
    string    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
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
    "next": "https://Endpoint/v2/recordsets?id=\u0026limit=10\u0026marker=2c9eb155587194ec01587224c9f9014a",
    "self": "https://Endpoint/v2/recordsets"
  },
  "metadata": {
    "total_count": 5
  },
  "recordsets": [
    {
      "create_at": "2016-11-17T11:56:03.439",
      "default": true,
      "id": "2c9eb155587194ec01587224c9f9014a",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014a"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns1.hotrot.de. xx.example.com. (1 7200 900 1209600 300)"
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "SOA",
      "update_at": "2016-11-17T11:56:03.827",
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "create_at": "2016-11-17T11:56:03.439",
      "default": true,
      "id": "2c9eb155587194ec01587224c9f9014c",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014c"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns2.hotrot.de.",
        "ns1.hotrot.de."
      ],
      "status": "ACTIVE",
      "ttl": 172800,
      "type": "NS",
      "update_at": "2016-11-17T11:56:03.827",
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "create_at": "2016-11-17T12:01:17.996",
      "default": true,
      "id": "2c9eb155587228570158722996ca0002",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587228570158722996c50001/recordsets/2c9eb155587228570158722996ca0002"
      },
      "name": "example.org.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns1.hotrot.de. xx.example.org. (1 7200 900 1209600 300)"
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "SOA",
      "update_at": "2016-11-17T12:56:03.827",
      "zone_id": "2c9eb155587228570158722996c50001",
      "zone_name": "example.org."
    },
    {
      "create_at": "2016-11-17T12:01:17.996",
      "default": true,
      "id": "2c9eb155587228570158722996ca0004",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587228570158722996c50001/recordsets/2c9eb155587228570158722996ca0004"
      },
      "name": "example.org.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "ns2.hotrot.de.",
        "ns1.hotrot.de."
      ],
      "status": "ACTIVE",
      "ttl": 172800,
      "type": "NS",
      "update_at": "2016-11-17T12:56:03.827",
      "zone_id": "2c9eb155587228570158722996c50001",
      "zone_name": "example.org."
    },
    {
      "create_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "id": "2c9eb155587228570158722b6ac30007",
      "links": {
        "self": "https://Endpoint/v2/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30007"
      },
      "name": "www.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "192.168.10.2",
        "192.168.10.1"
      ],
      "status": "ACTIVE",
      "ttl": 300,
      "type": "A",
      "update_at": "2016-11-17T12:56:03.827",
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
