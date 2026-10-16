# ShowFlowDetail

获取流详情

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/flows/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
```

## 请求示例

1. 执行 `hcloud Live ShowFlowDetail/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ShowFlowDetail/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value"
  }
}
```

```bash
hcloud Live ShowFlowDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    流名称
  region
    string    区域
  sources.[N].source_listener_address
    string    拉流地址
  sources.[N].source_listener_port
    integer    拉流端口，2077/2088不可选
  sources.[N].stream_id
    string    srt拉流streamid
  sources.[N].min_latency
    integer    最小时延，单位ms
  sources.[N].cidr_whitelist.[N]
    array<string>    推流CIDR IP白名单列表
  sources.[N].description
    string    描述
  sources.[N].protocol
    string    协议，srt-caller，srt-listener
  sources.[N].name
    string    入流资源名称
  sources.[N].decryption.algorithm
    string    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  sources.[N].decryption.key_type
    string    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  sources.[N].decryption.passphrase
    string    srt解密秘钥，用于flow对srt流进行解密
  sources.[N].health_status
    string    **参数解释**：
    转推流状态
    **约束限制**：
    不涉及
    **取值范围**：
    - CONNECTED：转推中
    - DISCONNECTED：转推中断
  status
    string    状态
  flow_id
    string    流id
  outputs.[N].name
    string    名称
  outputs.[N].type
    string    类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "name": "ccccccc",
  "region": "cn-north-5",
  "sources": [
    {
      "decryption": {
        "algorithm": "aes256",
        "key_type": "srt-password",
        "passphrase": "******"
      },
      "description": "ccccccc",
      "name": "ccccccc",
      "protocol": "srt-caller",
      "source_listener_address": "10.10.10.10",
      "source_listener_port": 5000
    }
  ],
  "status": "ACTIVE"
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
