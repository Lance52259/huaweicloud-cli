# ShowDeploymentHostDetail

根据主机id查询主机详情。该接口于2024年09月30日后不再维护，推荐使用新版ShowHostDetail接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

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
hcloud CodeArtsDeploy ShowDeploymentHostDetail --cli-profile=profileName --group_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    主机集群id
  host_name
    string    主机名称
  ip
    string    IP，请输入弹性ip格式：161.17.101.12
  port
    integer    ssh端口，如：22
  os
    string    操作系统：windows|linux，需要和主机集群保持一致
  as_proxy
    boolean    是否为代理机
  proxy_host_id
    string    代理机id
  authorization.username
    string    用户名，可输入中英文，数字和符号(-_.)。
  authorization.password
    string    密码，认证类型为0时，密码必填。
  authorization.private_key
    string    密钥，认证类型为1时，密钥必填
  authorization.trusted_type
    integer    认证类型，0表示使用密码认证，1表示使用密钥认证
  install_icagent
    boolean    免费启用应用运维服务（AOM），提供指标监控、日志查询、告警功能（自动安装数据采集器 ICAgent，仅支持华为云linux主机）
  host_id
    string    主机id
  group_name
    string    主机集群名
  project_id
    string    项目id
  project_name
    string    项目名称
  permission.can_view
    boolean    是否有查看权限
  permission.can_edit
    boolean    是否有编辑权限
  permission.can_delete
    boolean    是否有删除权限
  permission.can_add_host
    boolean    是否有添加主机权限
  permission.can_connection_test
    boolean    是否测试主机连通性权限
  update_time
    string    更新时间
  lastest_connection_time
    string    最后连接时间
  connection_status
    string    连接状态
  owner_name
    string    拥有者名称
  updator_id
    string    维护者id
  create_time
    string    创建时间
  nick_name
    string    昵称
  owner_id
    string    拥有者id
  updator_name
    string    维护者名称
  connection_result
    string    连接结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "create_time": "2021-05-13 09:35:41",
  "group_id": "ab7647b0863c4e969c8949d38d591339",
  "host_id": "300d6d2e53624d0da08b182099ad10f7",
  "host_name": "100.101.28.215",
  "install_icagent": false,
  "ip": "100.101.28.215",
  "lastest_connection_time": "2021-05-13 09:36:11",
  "nick_name": "AB边账号",
  "os": "linux",
  "owner_id": "6baa7454109d47c192f22078fe6cda20",
  "owner_name": "devcloud_devcloud_l00490255_01",
  "permission": {
    "can_add_host": true,
    "can_connection_test": true,
    "can_delete": true,
    "can_edit": true,
    "can_view": true
  },
  "port": 22,
  "proxy_host_id": null,
  "update_time": "2021-05-13 09:35:41",
  "updator_id": "6baa7454109d47c192f22078fe6cda20",
  "updator_name": "devcloud_devcloud_l00490255_01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
