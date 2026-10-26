# ListAlarmWhitelist

This API is used to query the EIP alarm whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eip/alarm-whitelist/{{fw_instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    path    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --limit
    required    integer    query    Number of records displayed on each page. The value ranges from 1 to 1024.
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --ip_address
    optional    string    query    IP address
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAlarmWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAlarmWhitelist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "ip_address": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAlarmWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.list.[N].eip_id
    string    **Definition**
    EIP ID, which can be obtained by calling the API for querying the EIP list. Find the value in **data.records.id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.list.[N].fw_instance_id
    string    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.list.[N].object_id
    string    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.list.[N].public_ip
    string    **Definition**
    IPv4 address.
    **Constraints**
    N/A
    **Range**
    N/A  
    **Default Value**
    N/A
  data.list.[N].public_ipv6
    string    **Definition**
    IPv6 address.
    **Constraints**
    N/A
    **Range**
    N/A  
    **Default Value**
    N/A
  data.list.[N].type
    integer    **Definition**
    EIP whitelist attribute.
    **Constraints**
    N/A
    **Range**
    **0**: It is the EIP whitelist. **1**: It is not the EIP whitelist.
    **Default Value**
    N/A
  data.pages
    integer    Current number of pages.
  data.size
    integer    Number of records on each page.
  data.total
        Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "list": [
      {
        "device_name": "client_ipv6",
        "eip_id": "a40f3306-b7f3-428b-afe7-5ae1e7a5c594",
        "object_id": "",
        "public_ip": "100.100.100.100",
        "type": 1
      },
      {
        "device_name": "ecs-172",
        "eip_id": "5e9c7249-2c05-4c0e-a9ed-192af2c1d129",
        "fw_instance_id": "e743cfaf-8164-4807-aa13-d893d83313cf",
        "object_id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e",
        "public_ip": "100.200.200.200",
        "type": 0
      }
    ],
    "pages": 1,
    "size": 2,
    "total": 2
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
