# DeleteDomainKeyChain

删除指定域名的Key防盗链配置

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/guard/key-chain`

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
  --domain
    required    string    query    直播域名，包括推流域名和播放域名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live DeleteDomainKeyChain/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live DeleteDomainKeyChain/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "domain": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live DeleteDomainKeyChain/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "LIVE.100011003",
  "error_msg": "Unauthorized access to the interface, please contact the main account administrator to open the interface permissions"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.103011019",
  "error_msg": "The resource to access is not exists"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LIVE.100011005",
  "error_msg": "Server internal error, please try again later or contact customer service staff to help solve"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
