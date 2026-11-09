# CreateDeploymentHost

在指定主机集群下新建主机。该接口于2024年09月30日后不再维护，推荐使用新版CreateHost接口。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v2/host-groups/{{group_id}}/hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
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
  --os
    required    string    body    操作系统：windows|linux，需要和主机集群保持一致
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
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy CreateDeploymentHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy CreateDeploymentHost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "as_proxy": false,
    "authorization": {
      "password": "pwd",
      "private_key": "privatekey",
      "trusted_type": 0,
      "username": "username"
    },
    "host_name": "test",
    "install_icagent": true,
    "ip": "10.21.155.245",
    "os": "linux",
    "port": 22,
    "proxy_host_id": "1ac4c4c4870441b8befb031587fa64bc"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy CreateDeploymentHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
