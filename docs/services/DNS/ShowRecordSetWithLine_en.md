# ShowRecordSetWithLine

This API is used to query the record set information, including the name, ID, status, domain name, record value, tag, TTL, creation time, modification time, and description.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET 01 /v2.1/zones/{{zone_id}}/recordsets/{{recordset_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --recordset_id
    required    string    path    **Definition**
    Record set ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
hcloud DNS ShowRecordSetWithLine --cli-profile=profileName --recordset_id=value --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    **Definition**
    Record set ID
    **Range**
    N/A
  name
    string    **Definition**
    Record set name
    **Range**
    N/A
  description
    string    **Definition**
    The description of the record set.
    **Range**
    The value can contain a maximum of 255 characters.
  zone_id
    string    **Definition**
    Zone ID of the record set
    **Range**
    N/A
  zone_name
    string    **Definition**
    Zone name of the record set
    **Range**
    N/A
  type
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
  ttl
    integer    **Definition**
    Record set caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
    **Range**
    **1** to **2147483647**
  records.[N]
    array<string>    **Definition**
    Record set value
    **Range**
    N/A
  created_at
    string    **Definition**
    The time when the record set was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  updated_at
    string    **Definition**
    The time when the record set was last modified.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  status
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
  default
    boolean    **Definition**
    Whether the record set is created by default. A default record set cannot be deleted.
    **Range**
    N/A
  project_id
    string    **Definition**
    ID of the project to which the record set belongs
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
  line
    string    **Definition**
    Resolution line ID
    **Range**
    N/A
  weight
    integer    **Definition**
    Weight of the record set
    **Range**
    **0** to **1000**
  health_check_id
    string    **Definition**
    Health check ID
    **Range**
    N/A
  alias_target.resource_type
    string    **Definition**
    Services that support domain name aliases
    **Constraints**
    N/A
    **Range**
    - **cloudsite**: Enterprise Web Portal (EWP)
    - **waf**: Web Application Firewall (WAF)
    
    **Default Value**
    N/A
  alias_target.resource_domain_name
    string    **Definition**
    Domain name of the target service
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  bundle
    string    **Definition**
    Specification, which is the default specification. This field is reserved.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alias_target": null,
  "bundle": "free",
  "created_at": "2016-11-17T12:03:17.827",
  "default": false,
  "description": "This is an example record set.",
  "health_check_id": null,
  "id": "2c9eb155587228570158722b6ac30007",
  "line": "default_view",
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30007"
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
  "updated_at": "2016-11-17T12:56:03.827",
  "weight": 1,
  "zone_id": "2c9eb155587194ec01587224c9f90149",
  "zone_name": "example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
