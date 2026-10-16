# UpdateDeploymentHost

根据主机id修改主机信息。该接口于2024年9月30日后不再维护。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v2/host-groups/{{group_id}}/hosts/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    主机集群id
  --host_id
    required    string    path    主机id
  --as_proxy
    required    boolean    body    是否为代理机
  --authorization.trusted_type
    required    integer    body    认证类型，0表示使用密码认证，1表示使用密钥认证
  --authorization.username
    required    string    body    用户名，可输入中英文，数字和符号(-_.)。
  --host_name
    required    string    body    主机名称
  --ip
    required    string    body    IP，请输入弹性ip格式：161.17.101.12
  --port
    required    integer    body    ssh端口，如：22
  --authorization.password
    optional    string    body    密码，认证类型为0时，密码必填。
  --authorization.private_key
    optional    string    body    密钥，认证类型为1时，密钥必填
  --install_icagent
    optional    boolean    body    免费启用应用运维服务（AOM），提供指标监控、日志查询、告警功能（自动安装数据采集器 ICAgent，仅支持华为云linux主机）
  --proxy_host_id
    optional    string    body    代理机id
  --sync
    optional    boolean    body    是否将当前主机的密码信息同步到同一项目下其他主机集群中具有相同IP、用户名、端口的主机。
```

## 请求示例

1. 执行 `hcloud CodeArtsDeploy UpdateDeploymentHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateDeploymentHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "as_proxy": true,
    "authorization": {
      "password": "value",
      "private_key": "value",
      "trusted_type": 1,
      "username": "value"
    },
    "host_name": "value",
    "install_icagent": true,
    "ip": "value",
    "port": 1,
    "proxy_host_id": "value",
    "sync": true
  },
  "path": {
    "group_id": "value",
    "host_id": "value"
  }
}
```

```bash
hcloud CodeArtsDeploy UpdateDeploymentHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_id
    string    主机id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_id": "300d6d2e53624d0da08b182099ad10f7"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
