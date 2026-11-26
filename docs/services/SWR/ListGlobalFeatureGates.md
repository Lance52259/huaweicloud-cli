# ListGlobalFeatureGates

查询全局特性开关信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/feature-gates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud SWR ListGlobalFeatureGates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enableUserDefObs
    boolean    是否支持使用用户的obs桶
  enableEnterprise
    boolean    是否支持支持企业项目
  cerAvailable
    boolean    是否支持SWR企业版功能
  enableIntranetAccessSwitch
    boolean    是否展示创建内网访问的开关按钮
  enableConsoleAgency
    boolean    是否支持Console侧的一键委托
  enableV5CustomAgency
    boolean    是否支持IAM新平面的信任委托
  agencyName
    string    委托名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cerAvailable": false,
  "enableEnterprise": false,
  "enableUserDefObs": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
