# ModifyFlowOutput

更新转推输出

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/flows/outputs`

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
  --output_name
    required    string    query    输出名称
  --cidr_whitelist.[N]
    optional    array<string>    body    ip白名单，最大20条ip白名单
  --description
    optional    string    body    输出描述
  --destination
    optional    string    body    推流地址，支持ip和域名，最大值64
  --encryption.algorithm
    optional    string    body    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  --encryption.key_type
    optional    string    body    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  --encryption.passphrase
    optional    string    body    srt解密秘钥，用于flow对srt流进行解密
  --min_latency
    optional    integer    body    最小时延，单位毫秒，默认值2000，最小值10，最大值15000
  --output_status
    optional    string    body    输出状态，ENABLED：启用，DISABLED：禁用
  --port
    optional    integer    body    端口
  --stream_id
    optional    string    body    srt-caller模式支持设置streamid
```

## 请求示例

1. 执行 `hcloud Live ModifyFlowOutput/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live ModifyFlowOutput/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cidr_whitelist": [
      {}
    ],
    "description": "value",
    "destination": "value",
    "encryption": {
      "algorithm": "value",
      "key_type": "value",
      "passphrase": "value"
    },
    "min_latency": 1,
    "output_status": "value",
    "port": 1,
    "stream_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value",
    "output_name": "value"
  }
}
```

```bash
hcloud Live ModifyFlowOutput/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cidr_whitelist.[N]
    array<string>    ip白名单，最大20条ip白名单
  destination
    string    推流地址，支持ip和域名，最大值64
  name
    string    output名称，有效字符：大小写字母，数字，中划线，下划线;且只能以字母开头
  encryption.algorithm
    string    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  encryption.key_type
    string    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  encryption.passphrase
    string    srt解密秘钥，用于flow对srt流进行解密
  output_status
    string    输出状态，ENABLED：启用，DISABLED：禁用
  listener_address
    string    srt-listener模式，监听地址，不支持修改
  port
    integer    端口，如果ssrt-listener为监听端口，那么srt-caller为对端端口
  protocol
    string    协议，srt-caller，srt-listener
  stream_id
    string    srt-caller模式支持设置streamid
  description
    string    输出描述
  min_latency
    integer    最小时延，单位毫秒，默认值2000，最小值10，最大值15000
  health_status
    string    转推流状态，CONNECTED：转推中，DISCONNECTED：转推中断
  type
    string    输出类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cidr_whitelist": [
    "0.0.0.0/0"
  ],
  "description": "ccccc",
  "destination": "10.10.10.10",
  "encryption": {
    "algorithm": "aes256",
    "key_type": "srt-password",
    "passphrase": "******"
  },
  "health_status": "DISCONNECTED",
  "min_latency": 1000,
  "name": "test",
  "output_status": "ENABLED",
  "port": 2001,
  "protocol": "srt-caller"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "output_name test not exist in flow"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
