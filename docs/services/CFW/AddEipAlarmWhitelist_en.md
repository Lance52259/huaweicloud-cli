# AddEipAlarmWhitelist

This API is used to add an EIP to the alarm whitelist.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eip/alarm-whitelist`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    body    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --eip_infos.[N].eip_id
    optional    string    body    **Definition**
    EIP ID, which can be obtained by calling the API for querying the EIP list. Find the value in **data.records.id** (The period [.] is used to separate different levels of objects).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --eip_infos.[N].fw_instance_id
    optional    string    body    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --eip_infos.[N].object_id
    optional    string    body    **Definition**
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, the protected object ID belongs to the Internet border. If the value of **type** is **1**, the protected object ID belongs to the VPC border.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --eip_infos.[N].public_ip
    optional    string    body    **Definition**
    IPv4 address.
    **Constraints**
    N/A
    **Range**
    N/A  
    **Default Value**
    N/A
  --eip_infos.[N].public_ipv6
    optional    string    body    **Definition**
    IPv6 address.
    **Constraints**
    N/A
    **Range**
    N/A  
    **Default Value**
    N/A
  --eip_infos.[N].type
    optional    integer    body    **Definition**
    EIP whitelist attribute.
    **Constraints**
    N/A
    **Range**
    **0**: It is the EIP whitelist. **1**: It is not the EIP whitelist.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddEipAlarmWhitelist --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddEipAlarmWhitelist --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eip_infos": [
      {
        "eip_id": "string",
        "fw_instance_id": "string",
        "object_id": "string",
        "public_ip": "string",
        "public_ipv6": "string",
        "type": 0
      }
    ],
    "fw_instance_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW AddEipAlarmWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Firewall instance ID.
    **Constraints**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "0cf6f7a8-a062-455c-a5ac-1f2af9272af6"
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
