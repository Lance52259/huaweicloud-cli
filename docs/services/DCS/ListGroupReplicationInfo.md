# ListGroupReplicationInfo

查询读写分离实例和集群实例的分片和副本信息，其中，读写分离实例仅Redis4.0和Redis5.0的主备实例支持。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instance/{{instance_id}}/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ListGroupReplicationInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_list.[N].group_id
    string    分片id
  group_list.[N].group_name
    string    分片名称
  group_list.[N].replication_list.[N].replication_role
    string    副本角色，取值有：
    - master：表示主节点。
    - slave：表示从节点。
  group_list.[N].replication_list.[N].replication_ip
    string    副本IP。
  group_list.[N].replication_list.[N].is_replication
    boolean    是否是新加副本。
  group_list.[N].replication_list.[N].replication_id
    string    副本id。
  group_list.[N].replication_list.[N].node_id
    string    节点id。
  group_list.[N].replication_list.[N].status
    string    副本状态。
  group_list.[N].replication_list.[N].az_code
    string    副本所在的可用区
  group_list.[N].replication_list.[N].dimensions.[N].name
    string    监控维度名称
  group_list.[N].replication_list.[N].dimensions.[N].value
    string    维度取值
  group_count
    integer    实例分片总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_count": 3,
  "group_list": [
    {
      "group_id": "35e1bed6-7de5-4898-9eb2-c362c783df15",
      "group_name": "group-0",
      "replication_list": [
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6200"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cda0002d",
          "replication_id": "dfbd3f84-08bc-42f0-b538-01d03e6dc178",
          "replication_ip": "192.168.76.25",
          "replication_role": "master",
          "status": "Active"
        },
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6201"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cdb0002e",
          "replication_id": "63d4c880-7050-464f-ab19-c8a297474d7d",
          "replication_ip": "192.168.78.207",
          "replication_role": "slave",
          "status": "Active"
        }
      ]
    },
    {
      "group_id": "579a281f-6e63-4822-b0c7-e45c44b7c807",
      "group_name": "group-1",
      "replication_list": [
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6202"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cdbd002f",
          "replication_id": "6284c192-48d1-462b-8fd9-45dad067c1a2",
          "replication_ip": "192.168.73.164",
          "replication_role": "master",
          "status": "Active"
        },
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6203"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cdc80030",
          "replication_id": "b927de3b-42f3-45b5-b0e4-8547f0ef6727",
          "replication_ip": "192.168.77.172",
          "replication_role": "slave",
          "status": "Active"
        }
      ]
    },
    {
      "group_id": "c17305c6-6651-42d9-86bf-5a6087076eb7",
      "group_name": "group-2",
      "replication_list": [
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6204"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cdd90031",
          "replication_id": "caa6636d-a5c1-43b8-990a-3dc134da4522",
          "replication_ip": "192.168.76.143",
          "replication_role": "master",
          "status": "Active"
        },
        {
          "az_code": "cn-north-4b",
          "dimensions": [
            {
              "name": "dcs_instance_id",
              "value": "caf2d19f-7783-44b0-be46-8c9da3ef1e94"
            },
            {
              "name": "dcs_cluster_redis_node",
              "value": "8263dc69629c5b2d840e9816fa9c6205"
            }
          ],
          "is_replication": false,
          "node_id": "8abfa7aa73291f15017329e1cde50032",
          "replication_id": "4f46790d-a0b0-4a1b-aa02-1c554fccf62d",
          "replication_ip": "192.168.72.66",
          "replication_role": "slave",
          "status": "Active"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
