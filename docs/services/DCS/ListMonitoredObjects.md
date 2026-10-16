# ListMonitoredObjects

查询主维度对象列表，主维度ID当前支持dcs_instance_id，dcs_memcached_instance_id。
> 该接口当前仅在中国华南区开放。


- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/dims/monitored-objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dim_name
    required    string    query    主维度ID，当前支持dcs_instance_id，dcs_memcached_instance_id。
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0
```

## 请求示例

```bash
hcloud DCS ListMonitoredObjects --cli-profile=profileName --project_id=value --dim_name=value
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
    },
    {
      "dim_name": "dcs_cluster_proxy_node",
      "dim_route": "dcs_instance_id,dcs_cluster_proxy_node"
    }
  ],
  "instances": [
    {
      "dcs_instance_id": "fe909c47-8990-44a0-9154-d0a1e95e78fe",
      "name": "dcs-redis-single-node",
      "status": "RUNNING"
    },
    {
      "dcs_instance_id": "877e5ae3-482e-4c38-88a0-030a0fa6f399",
      "name": "dcs-redis-master-standby",
      "status": "RUNNING"
    },
    {
      "dcs_instance_id": "448ee851-1366-47f2-913a-e21032e690c4",
      "name": "dcs-proxy-cluster",
      "status": "RUNNING"
    }
  ],
  "router": [
    "dcs_instance_id"
  ],
  "total": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
