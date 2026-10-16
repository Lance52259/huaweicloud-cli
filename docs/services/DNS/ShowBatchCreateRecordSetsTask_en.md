# ShowBatchCreateRecordSetsTask

This API is used to query the task for batch creating record sets and return failed items by page.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2.1/zones/{{zone_id}}/recordsets/batch-create-task`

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
  --error_item_limit
    optional    integer    query    **Definition**
    The number of failed items returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    0 to 2000
    **Default Value**
    2000
  --error_item_offset
    optional    integer    query    **Definition**
    The offset of pagination query. It specifies the number of rows or records to skip from the beginning of the result set before retrieving the desired data.
    **Constraints**
    N/A
    **Range**
    0 to 2000
    **Default Value**
    0
```

## Examples

```bash
hcloud DNS ShowBatchCreateRecordSetsTask --cli-profile=profileName --zone_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    **Definition**
    ID of the task for batch creating record sets.
    **Range**
    N/A
  status
    string    **Definition**
    Task status.
    **Range**
    - **PENDING**: The task is being processed.
    - **DONE**: The task is complete.
  created_at
    string    **Definition**
    The time when the task was created.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  updated_at
    string    **Definition**
    The time when the task was updated.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
    **Range**
    N/A
  total_count
    integer    **Definition**
    The total number of record sets created in a batch.
    **Range**
    N/A
  success_count
    integer    **Definition**
    The number of record sets that were created.
    **Range**
    N/A
  error_count
    integer    **Definition**
    The number of record sets that failed to be created.
    **Range**
    N/A
  error_items.[N].name
    string    **Definition**
    Domain name.
    **Range**
    N/A
  error_items.[N].type
    string    **Definition**
    Record set type.
    **Range**
    - A: maps a domain name to specified IPv4 addresses.
    - AAAA: maps a domain name to specified IPv6 addresses.
    - MX: maps domain names to email servers.
    - CNAME: maps one domain name to another domain name or multiple domain names to one domain name.
    - TXT: stores text-based information associated with a domain name.
    - SRV: records the services provided by servers.
    - NS: specifies the authoritative DNS server of a domain name. It only applies to public domain name resolution.
    - REDIRECT_URL: specifies explicit URL forwarding. It only applies to public domain name resolution.
    - FORWARD_URL: specifies implicit URL forwarding. It only applies to public domain name resolution.
    - CAA: specifies the CA that issues HTTPS certificates for a domain name to prevent incorrect certificate issuing. It only applies to public domain name resolution.
    - PTR: maps an IP address back to a domain name. It only applies to private domain name resolution.
  error_items.[N].line
    string    **Definition**
    Resolution line ID.
    **Range**
    N/A
  error_items.[N].ttl
    integer    **Definition**
    How long a local DNS server caches a DNS record. It is measured in seconds. Longer TTLs reduce queries but delay updates.
    **Range**
    1 to 2147483647
  error_items.[N].weight
    integer    **Definition**
    Weight of the record set.
    **Range**
    0 to 1000
  error_items.[N].records.[N]
    array<string>    **Definition**
    The value returned for domain name resolution.
    **Range**
    N/A
  error_items.[N].status
    string    **Definition**
    The status of the record set.
    **Range**
    - **ERROR**: Failed
  error_items.[N].error_code
    string    **Definition**
    Error code.
    **Range**
    N/A
  error_items.[N].error_message
    string    **Definition**
    Error message.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2025-06-17T13:09:15.214",
  "error_count": 1,
  "error_items": [
    {
      "error_code": "DNS.0312",
      "error_message": "Duplicate record set exists. (name: www.example.com., type: A, records: 192.168.10.1, 192.168.10.2).",
      "line": "default_view",
      "name": "www.example.com.",
      "records": [
        "192.168.10.1",
        "192.168.10.2"
      ],
      "status": "ERROR",
      "ttl": 300,
      "type": "A",
      "weight": 1
    }
  ],
  "status": "DONE",
  "success_count": 1,
  "task_id": "9a186e66977dd48f01977e021c480cac",
  "total_count": 2,
  "updated_at": "2025-06-17T13:11:26.968"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
