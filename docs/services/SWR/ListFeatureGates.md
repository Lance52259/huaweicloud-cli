# ListFeatureGates

查询特性开关信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/feature-gates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
```

## 请求示例

```bash
hcloud SWR ListFeatureGates --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enableDomainName
    boolean    是否开启域名管理
  enableCombinationRetention
    boolean    老化策略是否支持多条规则
  enableArtifactScanning
    boolean    是否支持制品扫描
  enableArtifactGc
    boolean    是否支持制品清理
  enableRepositoryTag
    boolean    仓库是否支持标签
  enableNamespaceTag
    boolean    创建命名空间时是否支持传入标签以及查询命名空间列表是否支持根据标签过滤
  enableArtifactMetadata
    boolean    是否支持查询制品的Manifest信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enableCombinationRetention": false,
  "enableDomainName": true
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
