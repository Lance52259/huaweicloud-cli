# BatchShowNodesInformation

批量查询指定项目所有实例的节点信息、有效实例个数及节点个数。
创建中实例不返回节点信息。
仅支持Redis4.0和Redis5.0实例查询


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances-logical-nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，当前最大值为100。若不设置该参数，则为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
```

## 请求示例

```bash
hcloud DCS BatchShowNodesInformation --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询结果的实例总数
  instances.[N].instance_id
    string    实例ID
  instances.[N].node_count
    integer    当前实例节点总数
  instances.[N].nodes.[N].logical_node_id
    string    逻辑节点ID
  instances.[N].nodes.[N].name
    string    节点名称
  instances.[N].nodes.[N].status
    string    节点状态，所有值如下:
    - Creating：创建中。
    - Active：运行中。
    - Inactive：故障。
    - Deleting：删除中。
    - AddSharding：添加分片中。
  instances.[N].nodes.[N].az_code
    string    可用区code
  instances.[N].nodes.[N].node_role
    string    节点角色，所有值如下:
    - redis-server：Redis server节点。
    - redis-proxy：proxy节点。
  instances.[N].nodes.[N].node_type
    string    节点主从角色:
    - master：主
    - slave：从
    - proxy: proxy实例节点角色为"proxy"
  instances.[N].nodes.[N].node_ip
    string    节点的IP
  instances.[N].nodes.[N].node_port
    string    节点的port
  instances.[N].nodes.[N].node_id
    string    节点ID
  instances.[N].nodes.[N].priority_weight
    integer    节点权重
  instances.[N].nodes.[N].is_access
    boolean    节点的IP是否可直接访问
  instances.[N].nodes.[N].group_id
    string    分片ID
  instances.[N].nodes.[N].group_name
    string    分片名称
  instances.[N].nodes.[N].is_remove_ip
    boolean    是否从只读域名中摘除IP
  instances.[N].nodes.[N].replication_id
    string    副本id
  instances.[N].nodes.[N].dimensions.[N].name
    string    监控维度名称
  instances.[N].nodes.[N].dimensions.[N].value
    string    维度取值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "instances": [
    {
      "instance_id": "b4468cb1-4f75-4866-a49d-86959acc0c9c",
      "node_count": 2,
      "nodes": [
        {
          "az_code": "cn-north-7c",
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
          "group_id": "ace962d1-7841-4e50-9313-c239fd75dee3",
          "group_name": "group-0",
          "is_access": true,
          "is_remove_ip": false,
          "logical_node_id": "8f997eb512a92834bf5914be52ca8919",
          "name": "(replica)192.168.0.178",
          "node_id": "8a2c26c17f4d6516017f4d7b77940030",
          "node_ip": "192.168.0.178",
          "node_port": "6379",
          "node_role": "redis-server",
          "node_type": "slave",
          "priority_weight": 100,
          "replication_id": "e40aa09e-03c2-4319-86eb-5ef4ca637544",
          "status": "Active"
        }
      ]
    }
  ]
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
