# ListAddressSets

This API is used to query the address group list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/address-sets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --address
    optional    string    query    IP address
  --address_set_type
    optional    integer    query    Address group type: **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
  --address_type
    optional    integer    query    Address type: **0** (IPv4), **1** (IPv6).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --key_word
    optional    string    query    Keyword, including the name or part of the description of an address group.
  --query_address_set_type
    optional    integer    query    Type of the address group to be queried: **0** (user-defined address group), **1** (predefined address group). This parameter takes effect only if **address_set_type** is not **0** and **query_address_set_type** is **1**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAddressSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAddressSets --skeleton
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
    "address_set_type": 1,
    "address_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "query_address_set_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAddressSets --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Total number of address groups.
  data.records.[N].set_id
    string    Address group ID.
  data.records.[N].ref_count
    integer    Number of times an address group is referenced by rules.
  data.records.[N].description
    string    Description.
  data.records.[N].address_type
    integer    Address type: **0** (IPv4), **1** (IPv6).
  data.records.[N].object_id
    string    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  data.records.[N].address_set_type
    integer    Address group type: **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
  data.records.[N].name
    string    Address group name list.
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
        "address_set_type": 0,
        "address_type": 0,
        "description": "",
        "name": "test",
        "object_id": "cf18f0b1-0ce7-4eb8-83b6-4b33c8448e16",
        "ref_count": 0,
        "set_id": "50da1eff-e58d-4380-b899-a78f94137d3b"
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
