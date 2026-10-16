# ListNewHosts

根据主机集群id查询指定主机集群下的主机列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/resources/host-groups/{{group_id}}/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    项目id
  --as_proxy
    optional    boolean    query    是否为代理机
  --environment_id
    optional    string    query    环境id
  --key_field
    optional    string    query    主机名模糊查询信息
  --page_index
    optional    integer    query    页码数
  --page_size
    optional    integer    query    每页显示的条目数量，默认为10
  --sort_dir
    optional    string    query    排序方式：DESC、ASC，默认为DESC
  --sort_key
    optional    string    query    排序字段：as_proxy|host_name|owner_name，不传使用默认排序
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy ListNewHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListNewHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "as_proxy": true,
    "environment_id": "value",
    "key_field": "value",
    "page_index": 1,
    "page_size": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy ListNewHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    主机数量
  status
    string    请求成功失败状态
  result.[N].uuid
    string    主机id
  result.[N].ip
    string    主机IP
  result.[N].os
    string    主机操作系统
  result.[N].port
    integer    端口
  result.[N].authorization.username
    string    用户名，可输入中英文，数字和符号(-_.)。
  result.[N].authorization.password
    string    密码，认证类型为0时，密码必填。
  result.[N].authorization.private_key
    string    密钥，认证类型为1时，密钥必填
  result.[N].authorization.trusted_type
    integer    认证类型，0表示使用密码认证，1表示使用密钥认证
  result.[N].permission.can_view
    boolean    是否有查看权限
  result.[N].permission.can_edit
    boolean    是否有编辑权限
  result.[N].permission.can_delete
    boolean    是否有删除权限
  result.[N].permission.can_add_host
    boolean    是否有添加主机权限
  result.[N].permission.can_copy
    boolean    是否有复制主机权限
  result.[N].host_name
    string    主机名称
  result.[N].as_proxy
    boolean    是否为代理机
  result.[N].group_id
    string    主机集群id
  result.[N].proxy_host_id
    string    代理机id
  result.[N].owner_id
    string    主机所属人id
  result.[N].owner_name
    string    主机所属人名称
  result.[N].connection_status
    string    连通性状态
  result.[N].create_time
    string    创建时间
  result.[N].lastest_connection_time
    string    上次连通时间
  result.[N].connection_result
    string    连通性验证结果
  result.[N].nick_name
    string    主机所属人昵称
  result.[N].import_status
    string    导入状态
  result.[N].env_count
    integer    关联环境数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "as_proxy": false,
      "authorization": {
        "password": null,
        "private_key": null,
        "trusted_type": 0,
        "username": "root"
      },
      "connection_result": "连接成功",
      "connection_status": "success",
      "create_time": "2021-04-15 11:01:51",
      "env_count": 1,
      "group_id": "ab7647b0863c4e969c8949d38d591339",
      "host_name": "100.101.28.203",
      "import_status": null,
      "ip": "100.101.28.203",
      "lastest_connection_time": "2021-04-15 11:02:00",
      "nick_name": "AB边账号",
      "os": "linux",
      "owner_id": "6baa7454109d47c192f22078fe6cda20",
      "owner_name": "devcloud_devcloud_l00490255_01",
      "permission": {
        "can_add_host": true,
        "can_copy": true,
        "can_delete": true,
        "can_edit": true,
        "can_view": true
      },
      "port": 22,
      "proxy_host": null,
      "proxy_host_id": "",
      "uuid": "2cc913cc9a494f09b7320801ebacad02"
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
