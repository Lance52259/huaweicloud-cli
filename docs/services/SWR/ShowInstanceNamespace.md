# ShowInstanceNamespace

获取命名空间详情

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}`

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
    required    string    path    命名空间名称，小写字母或数字开头，后面跟小写字母、数字、点、下划线或中划线（其中点、下划线、中划线不能直接连续），小写字母或数字结尾，1-64个字符。
```

## 请求示例

```bash
hcloud SWR ShowInstanceNamespace --cli-profile=profileName --project_id=value --instance_id=value --namespace_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    命名空间名称
  metadata.public
    string    是否公开，可选true、false
  metadata.auto_scan
    string    上传制品时，是否自动触发制品扫描，可选true、false
  metadata.prevent_vul
    string    是否开启制品阻断，可选true、false
  metadata.severity
    string    阻断开启的场景下，如果存在漏洞，并且存在的漏洞严重程度高于此处定义的级别，则无法拉取镜像。可选值为"none", "low", "medium", "high", "critical"。
  namespace_id
    integer    命名空间ID
  created_at
    string    创建时间
  updated_at
    string    更新时间
  repo_count
    integer    镜像数量
  cve_allowlist.id
    integer    白名单ID
  cve_allowlist.namespace_id
    integer    漏洞白名单列表所属的命名空间ID
  cve_allowlist.expires_at
    integer    漏洞白名单的有效期时间，如果没有配置，则永不过期
  cve_allowlist.items.[N].cve_id
    string    CVE的ID, 比如：CVE-2019-10164
  cve_allowlist.creation_time
    string    漏洞白名单的创建时间
  cve_allowlist.update_time
    string    漏洞白名单的更新时间
  tags.[N].key
    string    标签键，最大长度128个unicode字符。
  tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-11-19T02:58:54.809Z",
  "metadata": {
    "public": "true"
  },
  "name": "library",
  "namespace_id": 1,
  "repo_count": 12,
  "updated_at": "2020-11-19T02:58:54.809Z"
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
