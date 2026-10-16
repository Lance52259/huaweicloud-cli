# ShowPrivateZone

This API is used to query information about a private zone. The information includes the domain name, zone ID, status, number of record sets, enterprise project, tags, TTL, creation time, modification time, and description.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET 04 /v2/zones/{{zone_id}}`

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
```

## Examples

```bash
hcloud DNS ShowPrivateZone --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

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
    **Range**
    N/A
  routers.[N].router_id
    string    ID of the associated VPC.
  routers.[N].router_region
    string    Region where the associated VPC is located.
  routers.[N].status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_DELETE: Deleting
    - ERROR: Failed
  proxy_pattern
    string    **Definition**
    Status of the recursive resolution proxy mode for subdomain names of private zones
    **Range**
    - **AUTHORITY**: The recursive resolution proxy is disabled for the zone.
    - **RECURSIVE**: The recursive resolution proxy is enabled for the zone.
  enterprise_project_id
    string    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2017-04-22T08:17:08.997",
  "description": "This is an example zone.",
  "email": "xx@example.com",
  "enterprise_project_id": "0",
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
  "ttl": 300,
  "updated_at": "2017-04-22T08:17:09.997",
  "zone_type": "private"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
