# ShowDdmDetail

Show Ddm Detail V3

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Parameter Explanation**：
    
    Instance ID, this parameter is the unique identifier of the instance.
    
    **Constraints**：
    
    Not applicable.
    
    **Value Range**：
    
    Must consist of English letters and digits, with a suffix of in09, and a length of 36 characters.
    
    **Default Value**：
    
    Not applicable.
```

## Examples

```bash
hcloud DDM ShowDdmDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].actions.[N].action
    string    **Parameter Explanation**：
    
    Lock
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].admin_user_name
    string    **Parameter Explanation**：
    
    Administrator account.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].alias
    string    **Parameter Explanation**：
    
    Instance alias.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].bpdomain_id
    string    **Parameter Explanation**：
    
    bpdomain_id。
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].cluster_mode
    string    **Parameter Explanation**：
    
    Cluster mode.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].create_at
    string    **Parameter Explanation**：
    
    Creation time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].create_fail_error_code
    string    **Parameter Explanation**：
    
    Create failure reason code.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].datastore_type
    string    **Parameter Explanation**：
    
    Database type.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].datastore_version
    string    **Parameter Explanation**：
    
    Database version.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].degrade_version_available
    boolean    **Parameter Explanation**：
    
    whether version can be downgraded
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].delete_at
    string    **Parameter Explanation**：
    
    Delete the time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].eip_binding_info
    object    **Parameter Explanation**：
    
    Bind the eip information.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].enable_ssl
    integer    **Parameter Explanation**：
    
    if support SSL.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].extend_map.{*}
    string    **Parameter Explanation**：
    
    Other information.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].frozen_time
    string    **Parameter Explanation**：
    
    Freeze the time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].endpoint
    string    **Parameter Explanation**：
    
    Group IP.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].extend_map.{*}
    string    **Parameter Explanation**：
    
    Other information.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].id
    string    **Parameter Explanation**：
    
    Group ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].ipv6_endpoint
    string    **Parameter Explanation**：
    
    ipv6。
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].is_default_group
    boolean    **Parameter Explanation**：
    
    if is default group
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].load_balance
    boolean    **Parameter Explanation**：
    
    Load balancing.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].name
    string    **Parameter Explanation**：
    
    Name.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].node_count
    integer    **Parameter Explanation**：
    
    Number of nodes.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].actions.[N].action
    string    **Parameter Explanation**：
    
    Lock
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].az_code
    string    **Parameter Explanation**：
    
    Availability zone code.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].id
    string    **Parameter Explanation**：
    
    Node ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].name
    string    **Parameter Explanation**：
    
    Name.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].status
    string    **Parameter Explanation**：
    
    Status.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].nodes.[N].subnet_id
    string    **Parameter Explanation**：
    
    Subnet ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].groups.[N].role
    string    **Parameter Explanation**：
    
    Role.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].id
    string    **Parameter Explanation**：
    
    Instance ID, this parameter serves as the unique identifier for the instance.
    
    **Parameter Range**：
    
    It can only consist of English letters and numbers, with the suffix "in09" and a total length of 36 characters.
  instances.[N].is_frozen
    boolean    **Parameter Explanation**：
    
    if be frozen
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].name
    string    **Parameter Explanation**：
    
    Instance name.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].new_version_available
    boolean    **Parameter Explanation**：
    
    whether version upgrade
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].only_default_group
    boolean    **Parameter Explanation**：
    
    whether only the default group
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].order_id
    string    **Parameter Explanation**：
    
    Order ID.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].pay_model
    string    **Parameter Explanation**：
    
    Payment model.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].period
    integer    **Parameter Explanation**：
    
    Cycle.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].port
    string    **Parameter Explanation**：
    
    Port.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].project_id
    string    **Parameter Explanation**:
    
    The project ID of the tenant in a specific Region.
    
    For the method to obtain it, please refer to [Obtain Project ID](https://support.huaweicloud.com/api-ddm/ddm_api_01_0063.html).
    
    **Constraints**:
    
    Not applicable.
    
    **Value Range**:
    
    Can only consist of English letters and numbers, and the length is 32 characters.
    
    **Default Value**:
    
    Not applicable.
  instances.[N].public_ip
    string    **Parameter Explanation**：
    
    Public IP.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].rollback_version_available
    boolean    **Parameter Explanation**：
    
    whether version can be rolled back
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].status
    string    **Parameter Explanation**：
    
    Status.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].tags_info
    object    **Parameter Explanation**：
    
    Label information.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].time_zone
    string    **Parameter Explanation**：
    
    Time zone.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].update_at
    string    **Parameter Explanation**：
    
    Update time.
    
    **Parameter Range**：
    
    Not applicable.
  instances.[N].user_id
    string    **Parameter Explanation**：
    
    Account ID.
    
    **Parameter Range**：
    
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "actions": null,
      "admin_user_name": "",
      "alias": null,
      "create_at": "2026-01-06T07:08:54.000+00:00",
      "create_fail_error_code": null,
      "datastore_type": null,
      "datastore_version": "3.1.5.0",
      "degrade_version_available": true,
      "eip_binding_info": null,
      "enable_ssl": 0,
      "extend_map": {
        "az_code": "cn-southwest-244a",
        "az_description": "cn-southwest-244a",
        "engine_id": "389d4df6-xxxx-xxxx-xxxx-7e7dd9e71783",
        "enterprise_project_id": "0",
        "security_group_id": "7932c40f-xxxx-xxxx-xxxx-383e38b9cd49",
        "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d",
        "vpc_id": "50dd8a41-xxxx-xxxx-xxxx-2fce22655cb0"
      },
      "frozen_time": null,
      "groups": [
        {
          "endpoint": "172.16.229.244:5066",
          "extend_map": {
            "architecture": "X86",
            "cbc_flavor_code": "ddm.c6.xlarge.2",
            "cpu_num": "4",
            "flavor_primary_key_id": "a615922f-xxxx-xxxx-xxxx-a595185febba",
            "ip_list": "172.16.229.244,172.16.229.244",
            "mem_num": "8",
            "node_count": "2",
            "node_id_list": "6556b2367fxxxxxxxxxxc9c322e76c63no09,0dda57c1c7xxxxxxxxxx603f8914ab0bno09",
            "node_status": "normal,normal",
            "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d",
            "subnet_id_list": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
          },
          "id": "d98da7e4cdxxxxxxxxxx507742c7c627gr09",
          "ipv6_endpoint": null,
          "is_default_group": true,
          "load_balance": false,
          "name": "group-default",
          "node_count": 2,
          "nodes": [
            {
              "actions": null,
              "az_code": "cn-southwest-244a",
              "id": "6556b2367fxxxxxxxxxxc9c322e76c63no09",
              "name": "ddm-jdk-cert2_node_02",
              "status": "normal",
              "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
            },
            {
              "actions": null,
              "az_code": "cn-southwest-244a",
              "id": "0dda57c1c7xxxxxxxxxx603f8914ab0bno09",
              "name": "ddm-jdk-cert2_node_01",
              "status": "normal",
              "subnet_id": "064ffac9-xxxx-xxxx-xxxx-35d4d7ec695d"
            }
          ],
          "role": "rw"
        }
      ],
      "id": "da1cdf532fxxxxxxxxxx730401dabe25in09",
      "is_frozen": false,
      "name": "ddm-jdk-cert2",
      "new_version_available": true,
      "only_default_group": true,
      "order_id": null,
      "pay_model": "0",
      "period": null,
      "port": "5066",
      "public_ip": null,
      "rollback_version_available": false,
      "status": "normal",
      "tags_info": {
        "sys_tags": [
          {
            "key": "_sys_enterprise_project_id",
            "value": "0"
          }
        ],
        "tags": []
      },
      "time_zone": "UTC+08:00",
      "update_at": "2026-01-14T13:22:03.000+00:00"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200412",
  "error_msg": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
