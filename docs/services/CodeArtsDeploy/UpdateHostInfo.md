# UpdateHostInfo

根据主机id编辑主机集群下主机信息。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`PUT /v1/resources/host-groups/{{group_id}}/hosts/{{host_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    主机集群id
  --host_id
    required    string    path    主机id
  --host_name
    required    string    body    主机名称
  --ip
    required    string    body    主机ip，如：161.17.101.12
  --port
    required    integer    body    ssh端口，如：22
  --as_proxy
    optional    boolean    body    是否为代理主机
  --authorization.password
    optional    string    body    密码，认证类型为0时，密码必填。
  --authorization.private_key
    optional    string    body    密钥，认证类型为1时，密钥必填
  --authorization.trusted_type
    optional    integer    body    认证类型，0表示使用密码认证，1表示使用密钥认证
  --authorization.username
    optional    string    body    用户名，可输入中英文，数字和符号(-_.)。
  --install_icagent
    optional    boolean    body    是否安装icAgent
  --proxy_host_id
    optional    string    body    代理主机id
  --sync
    optional    boolean    body    是否同步主机信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy UpdateHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy UpdateHostInfo --skeleton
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
    "install_icagent": false,
    "ip": "10.21.155.245",
    "port": 22,
    "proxy_host_id": "1ac4c4c4870441b8befb031587fa64bc",
    "sync": false
  },
  "path": {
    "group_id": "value",
    "host_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy UpdateHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  id
    string    主机id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "a94facdc4b1e40d799dbe6de91167072",
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
