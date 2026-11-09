# BatchCreateCombinedPublicRecordsetsTask

This API is used to submit the task for creating record sets for public zones in batches and return the task ID.

**[Public zones are global resources. Select the CN North-Beijing4 (cn-north-4) region.](tag:hws)**
**[Public zones are global resources. Select the AP-Singapore (ap-southeast-3) region.](tag:hws_hk)**

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/operation-task/batch-create-combined-recordset`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --records.[N]
    required    array<string>    body    **Definition**
    Value of the record set. The values vary depending on the record set type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recordset_name_prefixes.[N]
    required    array<string>    body    **Definition**
    The name of the record set.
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
    - CAA: specifies the CA that issues HTTPS certificates for a domain name to prevent incorrect certificate issuing. It only applies to public domain name resolution.
    
    **Default Value**
    N/A
  --zone_names.[N]
    required    array<string>    body    **Definition**
    The zone that hosts the record set.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --line
    optional    string    body    **Definition**
    Resolution line ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    default_view
  --ttl
    optional    integer    body    **Definition**
    How long a local DNS server caches a DNS record. It is measured in seconds. Longer TTLs reduce queries but delay updates.
    **Constraints**
    N/A
    **Range**
    1 to 2147483647
    **Default Value**
    300
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchCreateCombinedPublicRecordsetsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchCreateCombinedPublicRecordsetsTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "line": "string",
    "records": [
      {}
    ],
    "recordset_name_prefixes": [
      {}
    ],
    "ttl": 0,
    "type": "string",
    "zone_names": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS BatchCreateCombinedPublicRecordsetsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    **Definition**
    ID of the batch operation task.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "97a820bba45f04abba75f9f82525fb11"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
