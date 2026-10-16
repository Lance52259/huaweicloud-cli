# ShowPublicZone

This API is used to query information about a public zone. The information includes the domain name, zone ID, status, number of record sets, enterprise project, tags, TTL, creation time, modification time, and description.

**[Public zones are global resources. You need to select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. You need to select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `GET 01 /v2/zones/{{zone_id}}`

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
hcloud DNS ShowPublicZone --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Zone ID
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
    **public**: Public zone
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
  enterprise_project_id
    string    **Definition**
    The ID of the enterprise project to which the zone belongs. This parameter filters the zones under an enterprise project.
    **Range**
    The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
  masters.[N]
    array<string>    **Definition**
    Primary DNS servers, from which the secondary DNS servers get DNS information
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
  project_id
    string    **Definition**
    Project ID of the zone
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2016-11-17T11:56:03.439",
  "description": "This is an example zone.",
  "email": "xx@example.com",
  "enterprise_project_id": "0",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
