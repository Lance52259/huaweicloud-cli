# ListInstances

This API is used to batch query resources related to DNS query statistics.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/batch-query-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --dim_name.[N]
    required    array<string>    body    **Definition**
    Query dimensions supported by DNS batch query APIs.
    **Constraints**
    N/A
    **Range**
    - dns_public_zone_id: Public zone ID
    - dns_public_recordset_id: Public record set ID, which must be used together with **dns_public_zone_id**.
    - dns_private_zone_id: Private zone ID
    - vpc_id: VPC ID, which must be used together with **dns_private_zone_id**.
    **Default Value**
    N/A
  --ids.[N].[N]
    required    array<string>    body    Resource IDs reported by DNS, including the zone ID, record set ID, and VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS ListInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS ListInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dim_name": [
      {}
    ],
    "ids": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].dns_public_zone_id.id
    string    **Definition**
    Zone ID.
    **Range**
    N/A
  instances.[N].dns_public_zone_id.name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  instances.[N].dns_public_zone_id.status
    string    **Definition**
    The zone status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - PENDING_DISABLE: Disabling
    - DISABLE: Disabled
    - ERROR: Failed
  instances.[N].dns_public_zone_id.region
    string    **Definition**
    Region where the zone belongs.
    **Range**
    N/A
  instances.[N].dns_public_zone_id.enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    N/A
  instances.[N].dns_public_recordset_id.id
    string    **Definition**
    Record set ID.
    **Range**
    N/A
  instances.[N].dns_public_recordset_id.name
    string    **Definition**
    Domain name for which the record set is configured.
    **Range**
    N/A
  instances.[N].dns_public_recordset_id.status
    string    **Definition**
    Record set status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - PENDING_DISABLE: Disabling
    - DISABLE: Disabled
    - ERROR: Failed
  instances.[N].dns_public_recordset_id.type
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
  instances.[N].dns_private_zone_id.id
    string    **Definition**
    Zone ID.
    **Range**
    N/A
  instances.[N].dns_private_zone_id.name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  instances.[N].dns_private_zone_id.status
    string    **Definition**
    The zone status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - PENDING_DISABLE: Disabling
    - DISABLE: Disabled
    - ERROR: Failed
  instances.[N].dns_private_zone_id.region
    string    **Definition**
    Region where the zone belongs.
    **Range**
    N/A
  instances.[N].dns_private_zone_id.enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    N/A
  instances.[N].vpc_id.id
    string    **Definition**
    VPC ID.
    **Range**
    N/A
  instances.[N].vpc_id.name
    string    **Definition**
    VPC name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "dns_public_recordset_id": [
        {
          "id": "9a186e6689ce017c0189cfff487966cb",
          "name": "www.example.com."
        }
      ],
      "dns_public_zone_id": [
        {
          "enterprise_project_id": "0",
          "id": "9a175b9787bcc2710187c5ae33ad2670",
          "name": "example.com.",
          "region": "global"
        }
      ]
    },
    {
      "dns_public_recordset_id": [
        {
          "id": "9a175b9784c34a960184c35e4243000b",
          "name": "www.example.cn."
        }
      ],
      "dns_public_zone_id": [
        {
          "enterprise_project_id": "50b6a13d-4b22-4122-a100-e9915b9c1cff",
          "id": "9a175b9785770684018577afafe900dc",
          "name": "example.cn.",
          "region": "global"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
