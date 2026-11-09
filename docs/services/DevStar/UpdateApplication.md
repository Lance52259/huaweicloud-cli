# UpdateApplication

根据应用Id更新对应有权限的应用信息
- 允许更新信息的信息包含
name,description,icon

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`PUT /v3/applications/{{application_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
  --description
    optional    string    body    应用描述
  --icon
    optional    string    body    应用图标(传入图片的Base64编码,大小限制15k)
  --name
    optional    string    body    应用名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DevStar UpdateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar UpdateApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "icon": "string",
    "name": "string"
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DevStar UpdateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "name : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "应用不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
