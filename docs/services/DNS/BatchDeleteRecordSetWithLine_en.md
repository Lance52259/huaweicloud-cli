# BatchDeleteRecordSetWithLine

This API is used to batch delete record sets in a zone.
The response contains only the record sets that are deleted.
Both public and private zones are supported.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/zones/{{zone_id}}/recordsets`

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
  --recordset_ids.[N]
    required    array<string>    body    **Definition**
    ID list of record sets
    **Constraints**
    You can specify a maximum of 100 IDs.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchDeleteRecordSetWithLine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchDeleteRecordSetWithLine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "recordset_ids": [
      {}
    ]
  },
  "path": {
    "zone_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchDeleteRecordSetWithLine --cli-profile=profileName --cli-jsonInput=request.json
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
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets"
  },
  "metadata": {
    "total_count": 2
  },
  "recordsets": [
    {
      "created_at": "2016-11-17T11:56:03.439",
      "default": false,
      "id": "2c9eb155587194ec01587224c9f9014a",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014a"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "1.1.1.1"
      ],
      "set_id": null,
      "status": "PENDING_DELETE",
      "ttl": 300,
      "type": "A",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": null,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "created_at": "2016-11-17T11:56:03.439",
      "default": false,
      "id": "2c9eb155587194ec01587224c9f9014c",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014c"
      },
      "name": "1.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "2.2.2.2"
      ],
      "set_id": null,
      "status": "PENDING_DELETE",
      "ttl": 172800,
      "type": "A",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": null,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
