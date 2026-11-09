# UpdateBlackWhiteList

This API is used to update a blacklist or whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/black-white-list/{{list_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --list_id
    required    string    path    Blacklist or whitelist ID, which can be obtained through the [API for querying the blacklist or whitelist](ListBlackWhiteLists.xml). Find the value in **data.records.list_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --address
    required    string    body    IP address
  --address_type
    optional    integer    body    Address type: **0** (IPv4), **1** (IPv6).
  --description
    optional    string    body    Description.
  --direction
    optional    integer    body    Address direction: **0** (source), **1** (destination).
  --port
    optional    string    body    Port
  --protocol
    optional    integer    body    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateBlackWhiteList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateBlackWhiteList --skeleton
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
    "port": "string",
    "protocol": 0
  },
  "path": {
    "list_id": "value",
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
hcloud CFW UpdateBlackWhiteList --cli-profile=profileName --cli-jsonInput=request.json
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
    "id": "5d37afe6-c5b4-400d-8ff3-a8d6396d7ace",
    "name": "10.1.1.10"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200005",
  "error_msg": "Object not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
