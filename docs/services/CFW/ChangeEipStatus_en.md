# ChangeEipStatus

This API is used to enable or disable EIP protection. After a customer purchases an EIP, the customer needs to call ListEips to synchronize EIPs asset before enabling EIP protection for the first time. The **sync** field should be set to **1**.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eip/protect`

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
  --object_id
    required    string    body    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **0** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  --status
    required    integer    body    Status that an EIP will be changed to: **0** (protected), **1** (unprotected).
  --ip_infos.[N].id
    optional    string    body    EIP ID, which can be obtained by calling the API for querying the EIP list. Find the value in **data.records.id** (The period [.] is used to separate different levels of objects).
  --ip_infos.[N].public_ip
    optional    string    body    EIP IPv4 address, which can be obtained by calling the API for querying the EIP list. Find the value in **data.records.public_ip** (The period [.] is used to separate different levels of objects).
  --ip_infos.[N].public_ipv6
    optional    string    body    EIP IPv6 address, which can be obtained by calling the API for querying the EIP list. Find the value in **data.records.public_ipv6** (The period [.] is used to separate different levels of objects).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ChangeEipStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ChangeEipStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ip_infos": [
      {
        "id": "string",
        "public_ip": "string",
        "public_ipv6": "string"
      }
    ],
    "object_id": "string",
    "status": 0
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
hcloud CFW ChangeEipStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.object_id
    string    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If **type** is **0**, **object_id** is the ID of a protected object on the Internet border. If **type** is **1**, **object_id** is the ID of a protected object on the VPC border. Here, a protected object ID whose **type** is **0** is used. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
  data.fail_eip_id_list.[N]
    array<string>    List of EIP protection statuses that fail to be modified. The status can be **successful** or **fail**.
  data.fail_eip_list.[N].id
    string    ID of an EIP whose status fails to be changed.
  data.fail_eip_list.[N].error_message
    string    Error code of a status change failure.
  data.id
    string    Firewall ID, which can be obtained by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "fail_eip_id_list": [],
    "fail_eip_list": [],
    "id": "b0a2dacc-3886-4805-838e-281653d3cd1f",
    "object_id": "ae42418e-f077-41a0-9d3b-5b2f5ad9102b"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
