# ListContainerNetworkNodeList

This API is used to query the node list of a container cluster network.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/{{cluster_id}}/node`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Specifies the cluster ID.
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --query_field
    optional    string    query    Field
  --query_value
    optional    string    query    Query field value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerNetworkNodeList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerNetworkNodeList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "query_field": "value",
    "query_value": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerNetworkNodeList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  last_update_time
    integer    Latest data synchronization time
  data_list.[N].id
    string    Node ID.
  data_list.[N].name
    string    Node
  data_list.[N].status
    string    Status
  data_list.[N].ip_addr
    string    IP address
  data_list.[N].ipv6_addr
    string    IPv6 address.
  data_list.[N].private_ip_addr
    string    Private IP address
  data_list.[N].private_ipv6_addr
    string    Private IPv6 address
  data_list.[N].runtime_version
    string    Runtime version
  data_list.[N].os_version
    string    OS version
  data_list.[N].security_group
    string    Security group
  data_list.[N].server_id
    string    Server ID.
  data_list.[N].server_type
    string    Server type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "id": "0255ac100b03",
      "ip_addr": "100.85.118.255",
      "ipv6_addr": "2001:DB8::2AA:FF:C0A8:640A",
      "name": "assets-test-51208",
      "os_version": "Huawei Cloud EulerOS 2.0",
      "private_ip_addr": "192.168.0.59",
      "private_ipv6_addr": "2001:DB8::2AA:FF:C0A8:640A",
      "runtime_version": "containerd",
      "security_group": "assets-test-cce-node-tfzg2",
      "server_id": "7b7b819e-2cee-40ec-a7a1-c5f66d208613",
      "server_type": "ecs",
      "status": "Active"
    }
  ],
  "last_update_time": 1757900763234,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
