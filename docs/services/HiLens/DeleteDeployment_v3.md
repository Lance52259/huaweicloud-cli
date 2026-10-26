# DeleteDeployment

删除指定应用部署。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/ai-mgr/deployments/{{deployment_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Expired-Time
    optional    integer    header    离线场景超期时间，单位分钟，范围在1-86400
  --deployment_id
    required    string    path    部署ID
  --force_delete
    optional    boolean    query    强制删除，为true时表示前置删除
  --provider
    optional    string    query    平台提供者，分别为hilens及ief。当为hilens时，请求部署在hilens平台的相关数据
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HiLens DeleteDeployment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens DeleteDeployment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "deployment_id": "value",
    "project_id": "value"
  },
  "query": {
    "force_delete": true,
    "provider": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HiLens DeleteDeployment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deployment_id
    string    部署Id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deployment_id": "12312433235465654777"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
