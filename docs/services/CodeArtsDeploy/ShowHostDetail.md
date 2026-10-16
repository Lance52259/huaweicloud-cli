# ShowHostDetail

根据主机id查询主机详情。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --host_id
    required    string    path    主机id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ShowHostDetail --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  result.host_id
    string    主机id
  result.ip
    string    主机IP
  result.os
    string    主机操作系统
  result.port
    integer    端口号
  result.authorization.username
    string    用户名，可输入中英文，数字和符号(-_.)。
  result.authorization.password
    string    密码，认证类型为0时，密码必填。
  result.authorization.private_key
    string    密钥，认证类型为1时，密钥必填
  result.authorization.trusted_type
    integer    认证类型，0表示使用密码认证，1表示使用密钥认证
  result.permission.can_view
    boolean    是否有查看权限
  result.permission.can_edit
    boolean    是否有编辑权限
  result.permission.can_delete
    boolean    是否有删除权限
  result.permission.can_add_host
    boolean    是否有添加主机权限
  result.permission.can_copy
    boolean    是否有复制主机权限
  result.group_id
    string    主机集群id
  result.host_name
    string    主机名
  result.as_proxy
    boolean    是否为代理机
  result.proxy_host_id
    string    代理机id
  result.owner_name
    string    主机所属人名称
  result.connection_status
    string    连通性状态
  result.create_time
    string    创建时间
  result.update_time
    string    更新时间
  result.lastest_connection_time
    string    上次连通时间
  result.connection_result
    string    连通性验证结果
  result.install_icagent
    boolean    免费启用应用运维服务（AOM），提供指标监控、日志查询、告警功能（自动安装数据采集器 ICAgent，仅支持华为云linux主机）
  result.nick_name
    string    创建人昵称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "as_proxy": false,
    "authorization": {
      "password": null,
      "private_key": null,
      "trusted_type": 0,
      "username": "root"
    },
    "connection_result": "连接成功",
    "connection_status": "success",
    "create_time": "2021-05-13 09:35:41",
    "group_id": "ab7647b0863c4e969c8949d38d591339",
    "host_id": "300d6d2e53624d0da08b182099ad10f7",
    "host_name": "100.101.28.215",
    "install_icagent": false,
    "ip": "100.101.28.215",
    "lastest_connection_time": "2021-05-13 09:36:11",
    "nick_name": "AB边账号",
    "os": "linux",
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
    "proxy_host_id": null,
    "update_time": "2021-05-13 09:35:41"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
