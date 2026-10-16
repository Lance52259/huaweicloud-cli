# UpdateInstanceNamespace

修改命名空间

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称，小写字母或数字开头，后面跟小写字母、数字、点、下划线或中划线（其中点、下划线、中划线不能直接连续），小写字母或数字结尾，1-64个字符。
  --metadata.public
    required    string    body    是否公开，可选true、false
  --cve_allowlist.expires_at
    optional    integer    body    漏洞白名单的有效期时间，以自 1970 年 1 月 1 日以来的秒数表示；如果没有配置，则永不过期
  --cve_allowlist.id
    optional    integer    body    白名单ID，查询命名空间信息时，会返回白名单ID
  --cve_allowlist.items.[N].cve_id
    optional    string    body    CVE的ID, 比如：CVE-2019-10164
  --cve_allowlist.namespace_id
    optional    integer    body    漏洞白名单列表所属的命名空间ID
  --metadata.auto_scan
    optional    string    body    上传制品时，是否自动触发制品扫描，可选true、false
  --metadata.prevent_vul
    optional    string    body    是否开启制品阻断，可选true、false
  --metadata.severity
    optional    string    body    阻断开启的场景下，如果存在漏洞，并且存在的漏洞严重程度高于此处定义的级别，则无法拉取镜像。可选值为"none", "low", "medium", "high", "critical"。
```

## 请求示例

1. 执行 `hcloud SWR UpdateInstanceNamespace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInstanceNamespace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cve_allowlist": {
      "expires_at": 1,
      "id": 1,
      "items": [
        {
          "cve_id": "value"
        }
      ],
      "namespace_id": 1
    },
    "metadata": {
      "auto_scan": "value",
      "prevent_vul": "value",
      "public": "value",
      "severity": "value"
    }
  },
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud SWR UpdateInstanceNamespace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespace_name
    string    命名空间名称
  metadata.public
    string    是否公开，可选true、false
  metadata.auto_scan
    string    上传制品时，是否自动触发制品扫描，可选true、false
  metadata.prevent_vul
    string    是否开启制品阻断，可选true、false
  metadata.severity
    string    阻断开启的场景下，如果存在漏洞，并且存在的漏洞严重程度高于此处定义的级别，则无法拉取镜像。可选值为"none", "low", "medium", "high", "critical"。
  cve_allowlist.id
    integer    白名单ID，查询命名空间信息时，会返回白名单ID
  cve_allowlist.namespace_id
    integer    漏洞白名单列表所属的命名空间ID
  cve_allowlist.expires_at
    integer    漏洞白名单的有效期时间，以自 1970 年 1 月 1 日以来的秒数表示；如果没有配置，则永不过期
  cve_allowlist.items.[N].cve_id
    string    CVE的ID, 比如：CVE-2019-10164
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "public": "true"
  },
  "namespace_name": "library"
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
