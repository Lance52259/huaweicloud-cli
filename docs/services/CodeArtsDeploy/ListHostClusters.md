# ListHostClusters

按条件查询主机集群列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/resources/host-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    query    项目id
  --is_proxy_mode
    optional    integer    query    是否为代理机
  --name
    optional    string    query    主机集群模糊查询信息
  --os
    optional    string    query    操作系统：windows|linux
  --page_index
    optional    integer    query    页码数
  --page_size
    optional    integer    query    每页显示的条目数量，默认为10
  --slave_cluster_id
    optional    string    query    自定义资源池id
  --sort_field
    optional    string    query    排序字段：nick_name|name|owner_name|create_time，不传使用默认排序
  --sort_type
    optional    string    query    排序方式：DESC、ASC，默认为DESC
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListHostClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListHostClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "is_proxy_mode": 1,
    "name": "value",
    "os": "value",
    "page_index": 1,
    "page_size": 1,
    "project_id": "value",
    "slave_cluster_id": "value",
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListHostClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  total
    integer    主机集群个数
  result.[N].id
    string    主机集群id
  result.[N].host_count
    integer    集群内主机数量，一个主机集群内最多可添加200台主机
  result.[N].name
    string    主机集群名
  result.[N].project_id
    string    项目id
  result.[N].os
    string    操作系统：windows|linux
  result.[N].slave_cluster_id
    string    slave集群id，默认为null时使用默认slave集群，用户自定义slave时为slave集群id
  result.[N].description
    string    描述
  result.[N].permission.can_view
    boolean    是否有查看权限
  result.[N].permission.can_edit
    boolean    是否有编辑权限
  result.[N].permission.can_delete
    boolean    是否有删除权限
  result.[N].permission.can_add_host
    boolean    是否有添加主机权限
  result.[N].permission.can_manage
    boolean    是否有编辑主机集群权限矩阵的权限
  result.[N].permission.can_copy
    boolean    是否有复制主机权限
  result.[N].nick_name
    string    创建人名称
  result.[N].env_count
    integer    环境数量
  result.[N].is_proxy_mode
    integer    主机集群是否为代理机接入模式， 1：是 0：否
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "description": "11122211",
      "env_count": 1,
      "host_count": 1,
      "id": "ab7647b0863c4e969c8949d38d591339",
      "is_proxy_mode": 1,
      "name": "testwyk",
      "nick_name": "AB边账号",
      "os": "linux",
      "permission": {
        "can_add_host": true,
        "can_copy": true,
        "can_delete": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      },
      "project_id": "6039d4480efc4dddb178abff98719913",
      "slave_cluster_id": ""
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
