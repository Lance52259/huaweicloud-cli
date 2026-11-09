# BatchCreateRecordSetsTask

This API is used to submit the task for batch creating record sets and return the task ID.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/zones/{{zone_id}}/recordsets/batch-create-task`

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
  --recordsets.[N].records.[N]
    required    array<string>    body    **Definition**
    Value of the record set. The values vary depending on the record set type.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recordsets.[N].type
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
    - NS: specifies the authoritative DNS server of a domain name. It only applies to public domain name resolution.
    - REDIRECT_URL: specifies explicit URL forwarding. It only applies to public domain name resolution.
    - FORWARD_URL: specifies implicit URL forwarding. It only applies to public domain name resolution.
    - CAA: specifies the CA that issues HTTPS certificates for a domain name to prevent incorrect certificate issuing. It only applies to public domain name resolution.
    - PTR: maps an IP address back to a domain name. It only applies to private domain name resolution.
    
    **Default Value**
    N/A
  --recordsets.[N].description
    optional    string    body    **Definition**
    The description of the record set.
    **Constraints**
    N/A
    **Range**
    Maximum length: 255 characters.
    **Default Value**
    N/A
  --recordsets.[N].line
    optional    string    body    **Definition**
    Resolution line ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recordsets.[N].name
    optional    string    body    **Definition**
    Record set name or domain name.
    If the domain name ends with a dot (.), it is considered as a complete domain name. If the domain name does not contain a dot (.), it is considered as a domain name prefix. For example:
    If you enter **www** for **Name**, the domain name is **www.example.com.**
    If you enter **www.example.com.** (a domain name with a period at the end) for **Name**, the domain name is **www.example.com.**
    If you enter **www.example.com** (a domain name without a period at the end) for **Name**, the domain name is **www.example.com.example.com.**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --recordsets.[N].status
    optional    string    body    **Definition**
    The status of the record set.
    **Constraints**
    N/A
    **Range**
    - **ENABLE**
    - **DISABLE**
    
    **Default Value**
    **ENABLE**
  --recordsets.[N].ttl
    optional    integer    body    **Definition**
    How long a local DNS server caches a DNS record. It is measured in seconds. Longer TTLs reduce queries but delay updates.
    **Constraints**
    N/A
    **Range**
    1 to 2147483647
    **Default Value**
    300
  --recordsets.[N].weight
    optional    integer    body    **Definition**
    Weight of the record set.
    **Constraints**
    MX record sets do not support weights. When you create an MX record set, ignore the **Weight** field. If your MX record set has multiple values, enter multiple values. (If there are multiple MX records with the same name and line, they will be automatically combined into one record set.)
    **Range**
    0 to 1000
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS BatchCreateRecordSetsTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS BatchCreateRecordSetsTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "recordsets": [
      {
        "description": "string",
        "line": "string",
        "name": "string",
        "records": [
          {}
        ],
        "status": "string",
        "ttl": 0,
        "type": "string",
        "weight": 0
      }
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
hcloud DNS BatchCreateRecordSetsTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    **Definition**
    ID of the task for batch creating record sets.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "9a186e66977dd48f01977e021c480cac"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
