# ListMonitoredObjectsOfInstance

查询主维度下子维度监控对象列表，当前支持子维度的主维度ID的有 dcs_instance_id
> 该接口当前仅在中国华南区开放。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/dims/monitored-objects/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    主维度对象ID，与DCS实例列表中实例ID相同。
  --dim_name
    required    string    query    主维度ID，当前支持子维度的主维度ID的有dcs_instance_id。
```

## 请求示例

```bash
hcloud DCS ListMonitoredObjectsOfInstance --cli-profile=profileName --project_id=value --instance_id=value --dim_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  router.[N]
    array<string>    当前查询维度路由。如果是主维度，则数组中是自身ID。
  children.[N].dim_name
    string    维度名称，当前支持维度有dcs_instance_id、dcs_cluster_redis_node、 dcs_cluster_proxy_node和dcs_memcached_instance_id。
  children.[N].dim_route
    string    维度的路由，结构为主维度名称,当前维度名称，比如： dim_name字段为dcs_cluster_redis_node时，这个字段的值为dcs_instance_id,dcs_cluster_redis_node。
  instances.[N].dcs_instance_id
    string    测量对象ID，即实例的ID。
  instances.[N].name
    string    测量对象名称，即实例名称。
  instances.[N].status
    string    测量对象状态，即实例状态。
  dcs_cluster_redis_node.[N].dcs_instance_id
    string    测量对象ID，即节点的ID。
  dcs_cluster_redis_node.[N].name
    string    测量对象名称，即节点IP。
  dcs_cluster_redis_node.[N].dcs_cluster_redis_node
    string    维度dcs_cluster_redis_node的测量对象的ID。
  dcs_cluster_redis_node.[N].status
    string    测量对象状态，即节点状态。
  dcs_cluster_proxy_node.[N].dcs_instance_id
    string    测量对象ID，即节点的ID。
  dcs_cluster_proxy_node.[N].name
    string    测量对象名称，即节点IP。
  dcs_cluster_proxy_node.[N].dcs_cluster_proxy_node
    string    维度dcs_cluster_proxy_node 的测量对象的ID。
  dcs_cluster_proxy_node.[N].status
    string    测量对象状态，即节点状态。
  dcs_cluster_proxy2_node.[N].dcs_instance_id
    string    测量对象ID，即节点的ID。
  dcs_cluster_proxy2_node.[N].name
    string    测量对象名称，即节点IP。
  dcs_cluster_proxy2_node.[N].dcs_cluster_proxy2_node
    string    维度dcs_cluster_proxy2_node 的测量对象的ID。
  dcs_cluster_proxy2_node.[N].status
    string    测量对象状态，即节点状态。
  total
    integer    主维度监控对象的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "children": [
    {
      "dim_name": "dcs_cluster_redis_node",
      "dim_route": "dcs_instance_id,dcs_cluster_redis_node"
    }
  ],
  "dcs_cluster_redis_node": [
    {
      "dcs_cluster_redis_node": "b1f4aa9e4dae50888e58c9caecdfc108",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.145",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "e0e10e489a73487147928167396474bc",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.199",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "e797c3ba8bee782e25cdd4a90eb00517",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.243",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "d810fb44f9f7a359e000cf277a824c43",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.164",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "f25c37a4654d50b07e629fc2adfba60f",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(master)192.168.2.95",
      "status": "RUNNING"
    },
    {
      "dcs_cluster_redis_node": "da5149a20dc7caf35587e4d2433fe452",
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "(replica)192.168.2.51",
      "status": "RUNNING"
    }
  ],
  "instances": [
    {
      "dcs_instance_id": "03ca9da0-1104-40a5-b49d-5ef8e41bfd19",
      "name": "dcs-test001",
      "status": "RUNNING"
    }
  ],
  "router": [
    "dcs_instance_id"
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
