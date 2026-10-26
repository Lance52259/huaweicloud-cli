# ModifyFlowSources

修改流来源

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/flows/sources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Access-Control-Allow-External
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-External访问服务。
  --Access-Control-Allow-Internal
    optional    string    header    服务鉴权Token，服务开启鉴权，必须携带Access-Control-Allow-Internal访问服务。
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必填，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必填，请求的发生时间。
  --flow_id
    required    string    query    流id
  --source_name
    required    string    query    流源名称
  --source.name
    required    string    body    入流资源名称
  --source.protocol
    required    string    body    协议，srt-caller，srt-listener
  --source.cidr_whitelist.[N]
    optional    array<string>    body    推流CIDR IP白名单列表
  --source.decryption.algorithm
    optional    string    body    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  --source.decryption.key_type
    optional    string    body    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  --source.decryption.passphrase
    optional    string    body    srt解密秘钥，用于flow对srt流进行解密
  --source.description
    optional    string    body    描述
  --source.health_status
    optional    string    body    **参数解释**：
    转推流状态
    **约束限制**：
    不涉及
    **取值范围**：
    - CONNECTED：转推中
    - DISCONNECTED：转推中断
  --source.min_latency
    optional    integer    body    最小时延，单位ms
  --source.source_listener_address
    optional    string    body    拉流地址
  --source.source_listener_port
    optional    integer    body    拉流端口，2077/2088不可选
  --source.stream_id
    optional    string    body    srt拉流streamid
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live ModifyFlowSources/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyFlowSources/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "source": {
      "cidr_whitelist": [
        {}
      ],
      "decryption": {
        "algorithm": "value",
        "key_type": "value",
        "passphrase": "value"
      },
      "description": "value",
      "health_status": "value",
      "min_latency": 1,
      "name": "value",
      "protocol": "value",
      "source_listener_address": "value",
      "source_listener_port": 1,
      "stream_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value",
    "source_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live ModifyFlowSources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flow_id
    string    流id
  source.source_listener_address
    string    拉流地址
  source.source_listener_port
    integer    拉流端口，2077/2088不可选
  source.stream_id
    string    srt拉流streamid
  source.min_latency
    integer    最小时延，单位ms
  source.cidr_whitelist.[N]
    array<string>    推流CIDR IP白名单列表
  source.description
    string    描述
  source.protocol
    string    协议，srt-caller，srt-listener
  source.name
    string    入流资源名称
  source.decryption.algorithm
    string    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  source.decryption.key_type
    string    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  source.decryption.passphrase
    string    srt解密秘钥，用于flow对srt流进行解密
  source.health_status
    string    **参数解释**：
    转推流状态
    **约束限制**：
    不涉及
    **取值范围**：
    - CONNECTED：转推中
    - DISCONNECTED：转推中断
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "source": {
    "decryption": {
      "algorithm": "aes256",
      "key_type": "srt-password",
      "passphrase": "******"
    },
    "description": "test",
    "name": "test",
    "protocol": "srt-caller",
    "source_listener_address": "10.10.10.10",
    "source_listener_port": 5000
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "flow_id not exist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
