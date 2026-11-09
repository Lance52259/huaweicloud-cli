# AddBlackWhiteList

This API is used to create a blacklist or whitelist rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/black-white-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --address
    required    string    body    IP address
  --address_type
    required    integer    body    IP address type: **0** (IPv4), **1** (IPv6).
  --direction
    required    integer    body    Address direction: **0** (source), **1** (destination).
  --list_type
    required    integer    body    Blacklist/Whitelist type: **4** (blacklist), **5** (whitelist).
  --object_id
    required    string    body    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --port
    required    string    body    Destination port.
  --protocol
    required    integer    body    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  --description
    optional    string    body    Description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddBlackWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddBlackWhiteList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "address": "string",
    "address_type": 0,
    "description": "string",
    "direction": 0,
    "list_type": 0,
    "object_id": "string",
    "port": "string",
    "protocol": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW AddBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    Blacklist/Whitelist ID.
  data.name
    string    Name of the blacklist or whitelist. Its value is the address of the blacklist or whitelist.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "6e91797b-05bd-4c69-9454-6af905178729",
    "name": "10.10.1.3"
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
