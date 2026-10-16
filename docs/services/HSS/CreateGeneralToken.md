# CreateGeneralToken

获取 Access Token（通用认证）,Token有效期为24小时

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v1/general/auth/token`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_bind
    required    string    body    **参数解释**:
    网关绑定地址
    **约束限制**:
    必填
    **取值范围**:
    合法 IP 地址或域名格式
    **默认取值**:
    不涉及
  --gateway_mode
    required    string    body    **参数解释**:
    网关模式
    **约束限制**:
    必填
    **取值范围**:
    - local: 本地模式
    - remote: 远程模式
    
    **默认取值**:
    不涉及
  --gateway_port
    required    integer    body    **参数解释**:
    网关端口
    **约束限制**:
    必填
    **取值范围**:
    1 ~ 65535
    **默认取值**:
    不涉及
  --host_ip
    required    string    body    **参数解释**:
    主机IP
    **约束限制**:
    必填。主机的私有IP地址
    **取值范围**:
    合法的 IPv4 或 IPv6 地址格式
    **默认取值**:
    不涉及
  --hostname
    required    string    body    **参数解释**:
    主机名
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-255位
    **默认取值**:
    不涉及
  --install_key
    required    string    body    **参数解释**:
    安装密钥
    **约束限制**:
    必填
    **取值范围**:
    格式为 ik_ 前缀 + 随机字符串
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    body    **参数解释**:
    集群 ID
    **约束限制**:
    可选参数。仅在集群场景下传入
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --container_id
    optional    string    body    **参数解释**:
    容器 ID，用于标识运行在容器环境中的 Agent
    **约束限制**:
    可选参数。仅在容器场景下传入
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --mac_address
    optional    string    body    **参数解释**:
    MAC 地址
    **约束限制**:
    不涉及
    **取值范围**:
    格式为 XX:XX:XX:XX:XX:XX（6组十六进制，冒号分隔）
    **默认取值**:
    不涉及
  --namespace_id
    optional    string    body    **参数解释**:
    命名空间 ID
    **约束限制**:
    可选参数。仅在集群场景下传入
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --pod_id
    optional    string    body    **参数解释**:
    POD ID
    **约束限制**:
    可选参数。仅在集群场景下传入
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS CreateGeneralToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateGeneralToken --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "container_id": "value",
    "gateway_bind": "value",
    "gateway_mode": "value",
    "gateway_port": 1,
    "host_ip": "value",
    "hostname": "value",
    "install_key": "value",
    "mac_address": "value",
    "namespace_id": "value",
    "pod_id": "value"
  }
}
```

```bash
hcloud HSS CreateGeneralToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_token
    string    **参数解释**:
    JWT 格式的 access token
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-32768位
    **默认取值**:
    不涉及
  agent_id
    string    **参数解释**:
    Agent 唯一标识，UUID 格式，通过 POST /v1/agent/auth/token 接口获取 agent_id 后传入
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度36位，格式为 xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx（8-4-4-4-12 的十六进制字符串）
    **默认取值**:
    不涉及
  expires_in
    integer    **参数解释**:
    Token 有效期（秒）
    **约束限制**:
    不涉及
    **取值范围**:
    最小值60，最大值604800（7天）
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiJ9.eyJyb2xlIjoiYWdlbnQiLCJpZCI6IjI0NGE5Y2YxLWJiYzctM2M1Ny04NDRhLTJmMjdmNTEzYTM0MCIsInN1YiI6Imh0dHAtdG9rZW4iLCJpc3MiOiJtYXN0ZXIiLCJpYXQiOjE3ODc5MDAyODksImV4cCI6MTc4Nzk4NjY5MH0.V4JHNED7k8d1ogKw4Mh9Fs1ZmWdOENFG1HXO5gIfh_0",
  "agent_id": "244a9cf1-bbc7-3c57-844a-2f27f513a340",
  "expires_in": 86400
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
