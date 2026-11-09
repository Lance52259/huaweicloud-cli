# CreateFlowOutput

创建转推输出

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/flows/outputs`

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
  --[N].cidr_whitelist.[N]
    optional    array<string>    body    ip白名单，最大20条ip白名单
  --[N].description
    optional    string    body    输出描述
  --[N].destination
    optional    string    body    推流地址，支持ip和域名，最大值64
  --[N].encryption.algorithm
    optional    string    body    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  --[N].encryption.key_type
    optional    string    body    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  --[N].encryption.passphrase
    optional    string    body    srt解密秘钥，用于flow对srt流进行解密
  --[N].min_latency
    optional    integer    body    最小时延，单位毫秒，默认值2000，最小值10，最大值15000
  --[N].name
    optional    string    body    output名称，有效字符：大小写字母，数字，中划线，下划线;且只能以字母开头
  --[N].output_status
    optional    string    body    输出状态，ENABLED：启用，DISABLED：禁用
  --[N].port
    optional    integer    body    端口，如果ssrt-listener为监听端口，那么srt-caller为对端端口
  --[N].protocol
    optional    string    body    协议，srt-caller，srt-listener
  --[N].stream_id
    optional    string    body    srt-caller模式支持设置streamid
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateFlowOutput/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateFlowOutput/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cidr_whitelist": [
      {}
    ],
    "description": "这是个srt-listener的输出",
    "destination": "10.1.2.30",
    "encryption": {
      "algorithm": "aes128",
      "key_type": "speke",
      "passphrase": "string"
    },
    "min_latency": 2000,
    "name": "output_name_xxx",
    "output_status": "ENABLED",
    "port": 2025,
    "protocol": "srt-caller",
    "stream_id": "m=request"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "flow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateFlowOutput/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  flow_id
    string    流ID
  outputs.[N].cidr_whitelist.[N]
    array<string>    ip白名单，最大20条ip白名单
  outputs.[N].destination
    string    推流地址，支持ip和域名，最大值64
  outputs.[N].name
    string    output名称，有效字符：大小写字母，数字，中划线，下划线;且只能以字母开头
  outputs.[N].encryption.algorithm
    string    加密算法，aes128: 加密算法为aes-128，aes192:加密算法为aes-192，aes256: 加密算法为AES-256
  outputs.[N].encryption.key_type
    string    秘钥类型,speke:使用speke协议获取秘钥,static-key:静态秘钥,srt-password:SRT协议秘钥
    目前仅支持srt-password类型，其他类型暂不支持
  outputs.[N].encryption.passphrase
    string    srt解密秘钥，用于flow对srt流进行解密
  outputs.[N].output_status
    string    输出状态，ENABLED：启用，DISABLED：禁用
  outputs.[N].listener_address
    string    srt-listener模式，监听地址，不支持修改
  outputs.[N].port
    integer    端口，如果ssrt-listener为监听端口，那么srt-caller为对端端口
  outputs.[N].protocol
    string    协议，srt-caller，srt-listener
  outputs.[N].stream_id
    string    srt-caller模式支持设置streamid
  outputs.[N].description
    string    输出描述
  outputs.[N].min_latency
    integer    最小时延，单位毫秒，默认值2000，最小值10，最大值15000
  outputs.[N].health_status
    string    转推流状态，CONNECTED：转推中，DISCONNECTED：转推中断
  outputs.[N].type
    string    输出类型
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "flow_id": "ec897482-d24b-4d64-aa39-407980902b1d",
  "outputs": [
    {
      "cidr_whitelist": [
        "0.0.0.0/0"
      ],
      "description": "aaaaa",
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
      "port": 2000,
      "protocol": "srt-caller",
      "type": "Standard output"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "outputs[0] name test has been exist"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
