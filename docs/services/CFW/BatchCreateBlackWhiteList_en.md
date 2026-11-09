# BatchCreateBlackWhiteList

This API is used to add blacklist or whitelist items in batches.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/black-white-lists`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --list_items.[N].address
    required    string    body    **Definition**
    IP address.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  --list_items.[N].direction
    required    integer    body    **Definition**
    Direction.
    **Constraints**
    N/A
     **Range**
    **0**: source address
    **1**: destination address
    **Default Value**
    N/A
  --list_items.[N].protocol
    required    integer    body    **Definition**
    Protocol type.
    **Constraints**
    N/A
     **Range**
    **-1**: any
    **1**: ICMP
    **6**: TCP
    **17**: UDP
    **58**: ICMPV6
    **132**: SCTP
    It cannot be left blank for the manual type, and is empty for the automatic type.
    **Default Value**
    N/A
  --list_type
    required    integer    body    **Definition**
    List type.
    **Constraints**
    N/A
    **Range**
    **4**: blacklist
    **5**: whitelist
    **Default Value**
    N/A
  --object_id
    required    string    body    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the API for querying firewall instances. In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  --list_items.[N].address_type
    optional    integer    body    **Definition**
    IP address type.
    **Constraints**
    N/A
     **Range**
    **0**: IPV4
    **1**: IPV6
    **Default Value**
    N/A
  --list_items.[N].description
    optional    string    body    **Definition**
    Description.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  --list_items.[N].port
    optional    string    body    **Definition**
    Port.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW BatchCreateBlackWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW BatchCreateBlackWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "list_items": [
      {
        "address": "1.1.1.1",
        "address_type": 0,
        "description": "string",
        "direction": 0,
        "port": "string",
        "protocol": 6
      }
    ],
    "list_type": 0,
    "object_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW BatchCreateBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.duplicated_list.[N].address
    string    **Definition**
    IP address.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.duplicated_list.[N].address_type
    integer    **Definition**
    IP address type.
    **Constraints**
    N/A
     **Range**
    **0**: IPV4
    **1**: IPV6
    **Default Value**
    N/A
  data.duplicated_list.[N].description
    string    **Definition**
    Description.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.duplicated_list.[N].direction
    integer    **Definition**
    Direction.
    **Constraints**
    N/A
     **Range**
    **0**: source address
    **1**: destination address
    **Default Value**
    N/A
  data.duplicated_list.[N].port
    string    **Definition**
    Port.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.duplicated_list.[N].protocol
    integer    **Definition**
    Protocol type.
    **Constraints**
    N/A
     **Range**
    **-1**: any
    **1**: ICMP
    **6**: TCP
    **17**: UDP
    **58**: ICMPV6
    **132**: SCTP
    It cannot be left blank for the manual type, and is empty for the automatic type.
    **Default Value**
    N/A
  data.failed_list.[N].address
    string    **Definition**
    IP address.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.failed_list.[N].address_type
    integer    **Definition**
    IP address type.
    **Constraints**
    N/A
     **Range**
    **0**: IPV4
    **1**: IPV6
    **Default Value**
    N/A
  data.failed_list.[N].description
    string    **Definition**
    Description.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.failed_list.[N].direction
    integer    **Definition**
    Direction.
    **Constraints**
    N/A
     **Range**
    **0**: source address
    **1**: destination address
    **Default Value**
    N/A
  data.failed_list.[N].port
    string    **Definition**
    Port.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.failed_list.[N].protocol
    integer    **Definition**
    Protocol type.
    **Constraints**
    N/A
     **Range**
    **-1**: any
    **1**: ICMP
    **6**: TCP
    **17**: UDP
    **58**: ICMPV6
    **132**: SCTP
    It cannot be left blank for the manual type, and is empty for the automatic type.
    **Default Value**
    N/A
  data.success_list.[N].address
    string    **Definition**
    IP address.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.success_list.[N].address_type
    integer    **Definition**
    IP address type.
    **Constraints**
    N/A
     **Range**
    **0**: IPV4
    **1**: IPV6
    **Default Value**
    N/A
  data.success_list.[N].description
    string    **Definition**
    Description.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.success_list.[N].direction
    integer    **Definition**
    Direction.
    **Constraints**
    N/A
     **Range**
    **0**: source address
    **1**: destination address
    **Default Value**
    N/A
  data.success_list.[N].port
    string    **Definition**
    Port.
    **Constraints**
    N/A
     **Range**
    N/A
    **Default Value**
    N/A
  data.success_list.[N].protocol
    integer    **Definition**
    Protocol type.
    **Constraints**
    N/A
     **Range**
    **-1**: any
    **1**: ICMP
    **6**: TCP
    **17**: UDP
    **58**: ICMPV6
    **132**: SCTP
    It cannot be left blank for the manual type, and is empty for the automatic type.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "duplicated_list": [],
    "failed_list": [],
    "success_list": [
      {
        "address": "1.2.3.4",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      },
      {
        "address": "2.3.4.5",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      },
      {
        "address": "3.4.5.6",
        "address_type": 0,
        "direction": 0,
        "port": "1-65535",
        "protocol": -1
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
