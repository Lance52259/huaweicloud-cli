# ListEnvironmentHosts

查询环境内的主机列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{application_id}}/environments/{{environment_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --environment_id
    required    string    path    环境id
  --as_proxy
    optional    boolean    query    是否为代理机,true为代理机
  --key_field
    optional    string    query    主机名、ip关键字模糊搜索
  --page_index
    optional    integer    query    分页页码
  --page_size
    optional    integer    query    分页查询每页条数
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListEnvironmentHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListEnvironmentHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "environment_id": "value"
  },
  "query": {
    "as_proxy": true,
    "key_field": "value",
    "page_index": 1,
    "page_size": 1
  }
}
```

```bash
hcloud CodeArtsDeploy ListEnvironmentHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  total
    integer    总数量
  result.[N].host_id
    string    主机id
  result.[N].ip
    string    主机ip，如：161.17.101.12
  result.[N].port
    integer    ssh端口，如：22
  result.[N].permission.can_delete
    boolean    是否有删除权限
  result.[N].permission.can_deploy
    boolean    是否有部署权限
  result.[N].permission.can_edit
    boolean    是否有编辑权限
  result.[N].permission.can_manage
    boolean    是否有权限管理权限
  result.[N].permission.can_view
    boolean    是否有查看权限
  result.[N].group_id
    string    主机集群id
  result.[N].host_name
    string    主机名
  result.[N].as_proxy
    boolean    是否为代理机
  result.[N].proxy_host_id
    string    代理机id
  result.[N].proxy_host_name
    string    代理机名称
  result.[N].owner_id
    string    主机所属人id
  result.[N].owner_name
    string    主机所属人名称
  result.[N].connection_status
    string    连通性状态
  result.[N].lastest_connection_time
    string    上次连通时间
  result.[N].connection_result
    string    连通性验证结果
  result.[N].nick_name
    string    创建人昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "as_proxy": false,
      "connection_result": "连接失败",
      "connection_status": "failed",
      "group_id": "2a8c2da888c04a5eaff10d0787c90ea4",
      "host_id": "13c208e61c9541ab9895f450fd1cbf7c",
      "host_name": "test",
      "ip": "100.85.172.31",
      "lastest_connection_time": "2024-05-31 14:47:52",
      "nick_name": "devcloud_devcloud_l00490255_01",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_delete": true,
        "can_deploy": true,
        "can_edit": true,
        "can_manage": true,
        "can_view": true
      },
      "port": 22,
      "proxy_host_id": "",
      "proxy_host_name": null
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
