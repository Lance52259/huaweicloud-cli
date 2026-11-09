# CreateRecordSetWithBatchLines

This API is used to batch create record sets with the same name and type, but different routing lines. This operation is an atomic operation. If any parameter fails to pass the verification, the creation fails. Only public zones are supported.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/zones/{{zone_id}}/recordsets/batch/lines`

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
  --lines.[N].line
    required    string    body    **Definition**
    Resolution line ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --lines.[N].records.[N]
    required    array<string>    body    **Definition**
    Value of the record set. The value rules vary depending on the record set type.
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
  --lines.[N].ttl
    optional    integer    body    **Definition**
    The TTL of the record set. It is measured in seconds.
    **Constraints**
    N/A
    **Range**
    **1** to **2147483647**
    **Default Value**
    300
  --lines.[N].weight
    optional    integer    body    **Definition**
    Weight of the record set
    **Constraints**
    Rules for setting weights for record sets with the same name, type, and line are as follows:
    - Set weights for all of the record sets or do not set any weight for them.
    - If no weight is set, only one record set can be created.
    - When you set weights, you can create a maximum of 20 record sets.
    
    **Range**
    **0** to **1000**
    - If weight is set to **null**, no weight is set for the record set.
    - If weight is set to **0**, the record set is a secondary one.
    - If weight is greater than **0**, the record set is a primary one.
    
    **Default Value**
    **1**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateRecordSetWithBatchLines --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateRecordSetWithBatchLines --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "lines": [
      {
        "line": "string",
        "records": [
          {}
        ],
        "ttl": 0,
        "weight": 0
      }
    ],
    "name": "string",
    "type": "string"
  },
  "path": {
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateRecordSetWithBatchLines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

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
  recordsets.[N].created_at
    string    **Definition**
    The time when the record set was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  recordsets.[N].updated_at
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
  recordsets.[N].line
    string    **Definition**
    Resolution line ID
    **Range**
    N/A
  recordsets.[N].weight
    integer    **Definition**
    Weight of the record set
    **Range**
    **0** to **1000**
  recordsets.[N].health_check_id
    string    **Definition**
    Health check ID
    **Range**
    N/A
  recordsets.[N].alias_target.resource_type
    string    **Definition**
    Services that support domain name aliases
    **Constraints**
    N/A
    **Range**
    - **cloudsite**: Enterprise Web Portal (EWP)
    - **waf**: Web Application Firewall (WAF)
    
    **Default Value**
    N/A
  recordsets.[N].alias_target.resource_domain_name
    string    **Definition**
    Domain name of the target service
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recordsets.[N].bundle
    string    **Definition**
    Specification, which is the default specification. This field is reserved.
    **Range**
    N/A
  metadata.total_count
    integer    **Definition**
    Number of resources that meet the filter criteria. The number is irrelevant to **limit** or **offset**.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/batch/lines"
  },
  "metadata": {
    "total_count": 2
  },
  "recordsets": [
    {
      "created_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "health_check_id": "e55c6f3dc4e34c8e86353b664ae0e89f",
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
      "status": "PENDING_CREATE",
      "ttl": 300,
      "type": "A",
      "updated_at": null,
      "weight": 0,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "created_at": "2016-11-17T12:03:17.827",
      "default": false,
      "description": "This is an example record set.",
      "health_check_id": "e55c6f3dc4e34c8e86353b664ae0e89c",
      "id": "2c9eb155587228570158722b6ac30008",
      "line": "Abroad",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587228570158722b6ac30008"
      },
      "name": "www.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "192.168.10.2",
        "192.168.10.1"
      ],
      "status": "PENDING_CREATE",
      "ttl": 300,
      "type": "A",
      "updated_at": null,
      "weight": 0,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
