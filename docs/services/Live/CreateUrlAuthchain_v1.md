# CreateUrlAuthchain

生成URL鉴权串

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/auth/chain`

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
  --app
    required    string    body    应用名称，与推流或播放地址中的AppName一致。
  --domain
    required    string    body    播放域名或推流域名
  --domain_type
    required    string    body    域名类型
  --stream
    required    string    body    流名称，与推流或播放地址中的StreamName一致。
  --check_level
    optional    integer    body    鉴权方式C必选。
    检查级别。LiveID由AppName和StreamName组成,即"<app_name>/<stream_name>"。
    包含如下取值：
    - 3：只检查LiveID是否匹配，不检查鉴权URL是否过期。
    - 5：检查LiveID是否匹配，Timestamp是否超时。
  --start_time
    optional    string    body    用户定义的有效访问时间起始点；例如：2006-01-02T15:04:05Z07:00
    不传或为空表示当前时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live CreateUrlAuthchain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live CreateUrlAuthchain/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app": "string",
    "check_level": 3,
    "domain": "string",
    "domain_type": "pull",
    "start_time": "string",
    "stream": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live CreateUrlAuthchain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keychain.[N]
    array<string>    生成的鉴权串列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keychain": [
    "http://pull.domain.com/live/stream.flv?secret=xxx\u0026time=ttt",
    "rtmp://pull.domain.com/live/stream?secret=xxx\u0026time=ttt"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "参数校验失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
