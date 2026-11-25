# ShowInstanceRepository

获取制品仓库详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories/{{repository_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --repository_name
    required    string    path    仓库名称
```

## 请求示例

```bash
hcloud SWR ShowInstanceRepository --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value --repository_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    仓库ID
  name
    string    仓库名称
  namespace_name
    string    命名空间名称
  namespace_id
    integer    命名空间ID
  tag_count
    integer    仓库内的制品版本数量
  pull_count
    integer    被下载总次数
  artifact_count
    integer    制品包总数
  description
    string    描述
  created_at
    string    创建时间
  updated_at
    string    更新时间
  tags.[N].key
    string    标签键，最大长度128个unicode字符。
  tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "artifact_count": 12,
  "description": "test",
  "id": 158,
  "name": "test",
  "namespace_id": 36,
  "namespace_name": "ccccc",
  "pull_count": 12,
  "tag_count": 1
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
