# ShowNodesInformation

查询指定实例的节点信息。
仅支持Redis4.0和Redis5.0实例查询。
创建中实例不返回节点信息。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/logical-nodes`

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
hcloud DCS ShowNodesInformation --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    实例ID
  total
    integer    节点数量
  nodes.[N].logical_node_id
    string    逻辑节点ID
  nodes.[N].name
    string    节点名称
  nodes.[N].status
    string    节点状态，所有值如下:
    - Creating：创建中。
    - Active：运行中。
    - Inactive：故障。
    - Deleting：删除中。
    - AddSharding：添加分片中。
  nodes.[N].az_code
    string    可用区code
  nodes.[N].node_role
    string    节点角色，所有值如下:
    - redis-server：Redis server节点。
    - redis-proxy：proxy节点。
  nodes.[N].node_type
    string    节点主从角色:
    - master：主
    - slave：从
    - proxy: proxy实例节点角色为"proxy"
  nodes.[N].node_ip
    string    节点的IP
  nodes.[N].node_port
    string    节点的port
  nodes.[N].node_id
    string    节点ID
  nodes.[N].priority_weight
    integer    节点权重
  nodes.[N].is_access
    boolean    节点的IP是否可直接访问
  nodes.[N].group_id
    string    分片ID
  nodes.[N].group_name
    string    分片名称
  nodes.[N].is_remove_ip
    boolean    是否从只读域名中摘除IP
  nodes.[N].replication_id
    string    副本id
  nodes.[N].dimensions.[N].name
    string    监控维度名称
  nodes.[N].dimensions.[N].value
    string    维度取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "11368fbb-de1e-4613-9080-1c374b71a1af",
  "nodes": [
    {
      "az_code": "cn-north-7b",
      "dimensions": [
        {
          "name": "dcs_instance_id",
          "value": "11368fbb-de1e-4613-9080-1c374b71a1af"
        },
        {
          "name": "dcs_cluster_redis_node",
          "value": "79653bcbd0e5c104fefedd188aa372d6"
        }
      ],
      "group_id": "6e0f6e95-57cd-4baf-86d6-bea8815b25a8",
      "group_name": "group-0",
      "is_access": true,
      "is_remove_ip": false,
      "logical_node_id": "79653bcbd0e5c104fefedd188aa372d6",
      "name": "(master)192.168.68.157",
      "node_id": "ff80808189bf92a50189d330303b77aa",
      "node_ip": "192.168.68.157",
      "node_role": "redis-server",
      "node_type": "master",
      "priority_weight": 100,
      "replication_id": null,
      "status": "Active"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid offset in the request."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DCS.5000",
  "error_msg": "Internal service error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
