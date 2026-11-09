# UpdatePrivateZone

This API is used to modify the basic information of a private zone, including the TTL and description.

- Service: DNS (DNS)
- API Version: v2
- Request: `PATCH 06 /v2/zones/{{zone_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --description
    optional    string    body    **Definition**
    The description of the zone.
    **Constraints**
    N/A
    **Range**
    The value can contain a maximum of 255 characters.
    **Default Value**
    This parameter is left blank by default, indicating that the original value is retained.
  --email
    optional    string    body    **Definition**
    Email address of the administrator who manages the zone. The email address is used to generate the SOA record set of the zone.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    This parameter is left blank by default, indicating that the original value is retained.
  --ttl
    optional    integer    body    **Definition**
    Caching duration of the SOA record set, in seconds
    **Constraints**
    N/A
    **Range**
    **1** to **2147483647**
    **Default Value**
    This parameter is left blank by default, indicating that the original value is retained.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS UpdatePrivateZone --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS UpdatePrivateZone --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "email": "string",
    "ttl": 0
  },
  "path": {
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS UpdatePrivateZone --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  id
    string    **Definition**
    Zone ID, which is a UUID used to identify the zone
    **Range**
    N/A
  name
    string    **Definition**
    Zone
    **Range**
    N/A
  description
    string    **Definition**
    The description of the zone.
    **Range**
    The value can contain a maximum of 255 characters.
  email
    string    **Definition**
    Email address of the administrator who manages the zone. The email address is used to generate the SOA record set of the zone.
    **Range**
    N/A
  zone_type
    string    **Definition**
    Zone type
    **Range**
    **private**: Private zone
  ttl
    integer    **Definition**
    The TTL specified in the SOA record in the zone. It is measured in seconds.
    **Range**
    **1** to **2147483647**
  serial
    integer    **Definition**
    Sequence number used to identify zone file changes in the SOA record set of the zone. The sequence number is used for synchronization between the primary and secondary nodes.
    This parameter is reserved.
    **Range**
    N/A
  status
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
  record_num
    integer    **Definition**
    Number of record sets for the zone
    **Range**
    N/A
  pool_id
    string    **Definition**
    Pool ID of the zone, which is assigned by the system
    **Range**
    N/A
  project_id
    string    **Definition**
    Project ID of the zone
    **Range**
    N/A
  created_at
    string    **Definition**
    The time when the zone was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  updated_at
    string    **Definition**
    The time when the zone was last modified.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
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
  masters.[N]
    array<string>    **Definition**
    Primary DNS servers, from which the secondary DNS servers get DNS information
    Currently, this parameter is not used.
    **Range**
    N/A
  routers.[N].status
    string    **Definition**
    The status of the associated VPC.
    **Range**
    N/A
  routers.[N].router_id
    string    **Definition**
    ID of the associated VPC
    **Range**
    N/A
  routers.[N].router_region
    string    **Definition**
    Region where the associated VPC is located
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2017-04-22T08:17:08.997",
  "description": "This is an example zone.",
  "email": "xx@example.com",
  "id": "ff8080825b8fc86c015b94bc6f8712c3",
  "links": {
    "self": "https://Endpoint/v2/zones/ff8080825b8fc86c015b94bc6f8712c3"
  },
  "masters": [],
  "name": "example.com.",
  "pool_id": "ff8080825ab738f4015ab7513298010e",
  "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
  "record_num": 2,
  "routers": [
    {
      "router_id": "19664294-0bf6-4271-ad3a-94b8c79c6558",
      "router_region": "xx",
      "status": "ACTIVE"
    }
  ],
  "serial": 1,
  "status": "ACTIVE",
  "ttl": 300,
  "updated_at": "2017-04-22T08:17:10.849",
  "zone_type": "private"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
