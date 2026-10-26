# ListServiceItems

This API is used to query the service group member list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service-items`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --set_id
    required    string    query    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --key_word
    optional    string    query    Query field, which can be a service group member name or a part of the service group member description.
  --query_service_set_type
    optional    integer    query    Type of the service group to be queried: **0** (user-defined service group), **1** (predefined service group). This parameter is valid only if **set_id** is the ID of a predefined service group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListServiceItems --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListServiceItems --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "key_word": "value",
    "limit": 1,
    "offset": 1,
    "query_service_set_type": 1,
    "set_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListServiceItems --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Total number of service group members.
  data.set_id
    string    Service group ID.
  data.records.[N].item_id
    string    Service member ID.
  data.records.[N].protocol
    integer    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].source_port
    string    Source port.
  data.records.[N].dest_port
    string    Destination port.
  data.records.[N].description
    string    Service member description.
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
        "description": "",
        "dest_port": "0",
        "item_id": "805b711d-c558-41e3-aab1-a4b8c3f1f90b",
        "protocol": 1,
        "source_port": "0"
      }
    ],
    "set_id": "7cdebed3-af07-494e-a3c2-b88bb8d58b57",
    "total": 1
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
