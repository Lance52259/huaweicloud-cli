# ListServiceSets

This API is used to obtain the service group list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service-sets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of query records on each page. The value ranges from 1 to 1024.
  --object_id
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --key_word
    optional    string    query    Keyword, which can be the service group name or part of the service group description.
  --query_service_set_type
    optional    integer    query    Type of the service group to be queried: **0** (user-defined service group), **1** (predefined service group).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListServiceSets --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListServiceSets --skeleton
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
    "object_id": "value",
    "offset": 1,
    "query_service_set_type": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListServiceSets --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    Query the total number of service groups.
  data.records.[N].set_id
    string    Service group ID.
  data.records.[N].name
    string    Service group name.
  data.records.[N].description
    string    Service group description.
  data.records.[N].service_set_type
    integer    Service group type: **0** (user-defined service group), **1** (common web service), **2** (common remote login and ping), or **3** (common database).
  data.records.[N].ref_count
    integer    Number of times a service group is referenced by rules.
  data.records.[N].project_id
    string    Project ID.
  data.records.[N].protocols.[N]
    array<integer>    Protocol list. Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 50,
    "offset": 0,
    "records": [
      {
        "name": "test",
        "project_id": "2349ba469daf4b7daf268bb0261d18b0",
        "protocols": [
          6
        ],
        "ref_count": 2,
        "service_set_type": 0,
        "set_id": "6f475bad-5d33-45d1-98f8-c79f2f308d5a"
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
