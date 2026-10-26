# ListEips

This API is used to query the EIP list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eips/protect`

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
    required    string    query    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **0** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --offset
    required    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --address_type
    optional    integer    query    Address type: **0** (IPv4), **1** (IPv6).
  --device_key
    optional    string    query    Device keyword, which is the name or ID of the asset bound to an EIP.
  --enterprise_project_id
    optional    string    query    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --eps_id
    optional    string    query    Enterprise project ID of the EIP, which can be obtained by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
  --fw_instance_id
    optional    string    query    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
  --fw_key_word
    optional    string    query    Firewall keyword, which can be queried based on the firewall ID or name. For details, see [Obtaining a Firewall ID](cfw_02_0028.xml).
  --key_word
    optional    string    query    Keyword for querying the protected EIP list. You can set an EIP ID or an EIP.
  --status
    optional    string    query    Protection status: null (all), **0** (enabled), or **1** (disabled).
  --sync
    optional    integer    query    Whether to synchronize tenant EIP data: **0** (no), **1** (yes)
  --tags
    optional    string    query    You can obtain the tag list by querying it on the EIP console.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListEips --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListEips --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address_type": 1,
    "device_key": "value",
    "enterprise_project_id": "value",
    "eps_id": "value",
    "fw_instance_id": "value",
    "fw_key_word": "value",
    "key_word": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "status": "value",
    "sync": 1,
    "tags": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    Number of records displayed on each page. The value ranges from 1 to 1024.
  data.offset
    integer    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  data.total
    integer    Query the total number of EIPs.
  data.records.[N].id
    string    EIP ID.
  data.records.[N].public_ip
    string    EIP.
  data.records.[N].status
    integer    EIP protection status: **0** (protected), **1** (unprotected).
  data.records.[N].public_ipv6
    string    EIP (IPv6).
  data.records.[N].enterprise_project_id
    string    Enterprise project ID of the account that the EIP belongs to.
  data.records.[N].device_id
    string    ID of the device (such as ECS and NAT) bound to the EIP.
  data.records.[N].device_name
    string    Name of the device (such as ECS and NAT) bound to the EIP
  data.records.[N].device_owner
    string    Owner of the device (such as ECS and NAT) bound to the EIP.
  data.records.[N].associate_instance_type
    string    **Definition**
    Associated instance type.
    **Constraints**
    N/A
    **Range**
    **PORT**: IPv4 cloud server
    **NATGW**: NAT gateway
    **ELB**: load balancer
    **VPN**: virtual private network
    **EVPN**: dedicated virtual private network
    **IPV6_PORT**: IPv6 cloud server
    **Default Value**
    N/A
  data.records.[N].fw_instance_name
    string    Firewall name.
  data.records.[N].fw_instance_id
    string    Firewall instance ID, which is automatically generated after a CFW instance is created. You can obtain the ID by calling the [API for querying a firewall instance](ListFirewallDetail.xml).
  data.records.[N].fw_enterprise_project_id
    string    Enterprise project ID of the firewall bound to the EIP.
  data.records.[N].object_id
    string    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **0** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  data.records.[N].tags
    string    Tag list.
  data.records.[N].domain_id
    string    ID of the user that an EIP belongs to, which can be obtained by calling the [API for querying domain information](cfw_02_0030.xml) under the EIP account.
  data.records.[N].fw_domain_id
    string    User that a firewall belongs to, which can be obtained by calling the [API for querying domain information](cfw_02_0030.xml) under the firewall account.
  data.records.[N].bypass_status
    integer    Bypass status: **0** (not bypassed), **1** (bypassed), **2** (failed)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 200,
    "offset": 0,
    "records": [
      {
        "associate_instance_type": "PORT",
        "bypass_status": 0,
        "device_id": "c87579ab-c76a-4afd-83ce-62e0f531f13e",
        "device_name": "test",
        "device_owner": "compute:test",
        "domain_id": "7d07807209524a4280266db9df63c4fa",
        "enterprise_project_id": "0",
        "fw_domain_id": "7d07807209524a4280266db9df63c4fa",
        "fw_enterprise_project_id": "default",
        "fw_instance_id": "546af3f8-88e9-47f2-a205-2346d7090925",
        "fw_instance_name": "test",
        "id": "465b34fe-e017-4831-a21c-9c6c753bb1f2",
        "object_id": "ae42418e-f077-41a0-9d3b-5b2f5ad9102b",
        "public_ip": "100.85.223.15",
        "status": 0,
        "tags": "combined_order_id=CBRCS23040615138M2KW912"
      }
    ],
    "total": 1
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00109004",
  "error_msg": "HTTP request error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
