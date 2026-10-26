# ListBlackWhiteLists

This API is used to query a blacklist or whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/black-white-lists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --list_type
    required    integer    query    Blacklist/Whitelist type: **4** (blacklist), **5** (whitelist).
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --address
    optional    string    query    IP address
  --address_type
    optional    integer    query    IP address type: **0** (IPv4), **1** (IPv6).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --port
    optional    string    query    Port
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListBlackWhiteLists --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListBlackWhiteLists --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": "value",
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "limit": 1,
    "list_type": 1,
    "object_id": "value",
    "offset": 1,
    "port": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListBlackWhiteLists --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.offset
    integer    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.total
    integer    Query the total number of blacklist/whitelist records.
  data.records.[N].list_id
    string    Blacklist/Whitelist ID.
  data.records.[N].direction
    integer    Direction of a blacklist/whitelist address: **0** (source address), **1** (destination address).
  data.records.[N].address_type
    integer    IP address type: **0** (IPv4), **1** (IPv6).
  data.records.[N].address
    string    IP address
  data.records.[N].protocol
    integer    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].port
    string    Port
  data.records.[N].description
    string    Description.
  data.records.[N].created_date
    integer    |- **Definition**: Specifies the time when the BlackWhiteList was created. **Range**: N/A
  data.records.[N].modified_date
    integer    |- **Definition**: Specifies the time when the BlackWhiteList was modified. **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 10,
    "offset": 0,
    "records": [
      {
        "address": "1.1.1.1",
        "address_type": 0,
        "created_date": 1765957339000,
        "description": "",
        "direction": 0,
        "list_id": "1310d401-daf5-44f2-8276-f79e1643984d",
        "modified_date": 1765957339000,
        "protocol": 6
      }
    ],
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.0020016",
  "error_msg": "Incorrect instance status."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
