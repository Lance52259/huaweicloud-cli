# CreateRecordSetWithLine

This API is used to add record sets of different types to a zone.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/zones/{{zone_id}}/recordsets`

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
  --name
    required    string    body    **Definition**
    The domain name, which is a fully qualified domain name (FQDN) suffixed with a zone name, that is, a complete host name ended with a period (.).
    Example: **www.example.com**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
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
  --alias_target.resource_domain_name
    optional    string    body    **Definition**
    Domain name of the target service
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --alias_target.resource_type
    optional    string    body    **Definition**
    Services that support domain name aliases
    **Constraints**
    N/A
    **Range**
    - **cloudsite**: Enterprise Web Portal (EWP)
    - **waf**: Web Application Firewall (WAF)
    
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    The description of the record set.
    **Constraints**
    N/A
    **Range**
    The value can contain a maximum of 255 characters.
    **Default Value**
    N/A
  --line
    optional    string    body    **Definition**
    Resolution line ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --records.[N]
    optional    array<string>    body    **Definition**
    Value of the record set. The value rules vary depending on the record set type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --status
    optional    string    body    **Definition**
    Status of the record set
    **Constraints**
    N/A
    **Range**
    - **ENABLE**: Resolution is enabled.
    - **DISABLE**: Resolution is disabled.
    
    **Default Value**
    **ENABLE**
  --tags.[N].key
    optional    string    body    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --tags.[N].value
    optional    string    body    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  --ttl
    optional    integer    body    **Definition**
    The TTL of the record set in the local DNS server. It is measured in seconds. Longer TTLs reduce queries but delay updates.
    **Constraints**
    N/A
    **Range**
    **1** to **2147483647**
    **Default Value**
    300
  --weight
    optional    integer    body    **Definition**
    The weight of the record set.
    **Constraints**
    Alias record sets do not support weights.
    **Range**
    **0** to **1000**
    **Default Value**
    - The default value for record sets of public zones is 1.
    - The default value for record sets of private zones is null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateRecordSetWithLine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateRecordSetWithLine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alias_target": {
      "resource_domain_name": "string",
      "resource_type": "string"
    },
    "description": "string",
    "line": "string",
    "name": "string",
    "records": [
      {}
    ],
    "status": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "ttl": 0,
    "type": "string",
    "weight": 0
  },
  "path": {
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateRecordSetWithLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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
    - **PENDING_CREATE**: The zone is being created.
    - **DISABLE**: The zone is disabled.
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
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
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
    "192.168.10.1",
    "192.168.10.2"
  ],
  "status": "PENDING_CREATE",
  "ttl": 300,
  "type": "A",
  "updated_at": null,
  "weight": 1,
  "zone_id": "2c9eb155587194ec01587224c9f90149",
  "zone_name": "example.com."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
