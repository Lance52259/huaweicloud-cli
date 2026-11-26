# ListInstanceNamespaces

获取命名空间列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --name
    optional    string    query    命名空间名称，小写字母或数字开头，后面跟小写字母、数字、点、下划线或中划线（其中点、下划线、中划线不能直接连续），小写字母或数字结尾，1-64个字符。
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    按列排序，可设置为updated_at（按更新时间排序）
  --order_type
    optional    string    query    排序类型，可设置为desc（降序）、asc（升序），与order_column配合使用
  --public
    optional    string    query    是否公开，非空且非true默认返回false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ListInstanceNamespaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceNamespaces --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_column": "value",
    "order_type": "value",
    "public": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ListInstanceNamespaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  namespaces.[N].name
    string    命名空间名称
  namespaces.[N].metadata.public
    string    是否公开，可选true、false
  namespaces.[N].metadata.auto_scan
    string    上传制品时，是否自动触发制品扫描，可选true、false
  namespaces.[N].metadata.prevent_vul
    string    是否开启制品阻断，可选true、false
  namespaces.[N].metadata.severity
    string    阻断开启的场景下，如果存在漏洞，并且存在的漏洞严重程度高于此处定义的级别，则无法拉取镜像。可选值为"none", "low", "medium", "high", "critical"。
  namespaces.[N].namespace_id
    integer    命名空间ID
  namespaces.[N].created_at
    string    创建时间
  namespaces.[N].updated_at
    string    更新时间
  namespaces.[N].repo_count
    integer    镜像数量
  namespaces.[N].cve_allowlist.id
    integer    白名单ID
  namespaces.[N].cve_allowlist.namespace_id
    integer    漏洞白名单列表所属的命名空间ID
  namespaces.[N].cve_allowlist.expires_at
    integer    漏洞白名单的有效期时间，如果没有配置，则永不过期
  namespaces.[N].cve_allowlist.items.[N].cve_id
    string    CVE的ID, 比如：CVE-2019-10164
  namespaces.[N].cve_allowlist.creation_time
    string    漏洞白名单的创建时间
  namespaces.[N].cve_allowlist.update_time
    string    漏洞白名单的更新时间
  namespaces.[N].tags.[N].key
    string    标签键，最大长度128个unicode字符。
  namespaces.[N].tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
  total
    integer    命名空间总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "namespaces": [
    {
      "created_at": "2021-02-19T08:23:28.519Z",
      "metadata": {
        "public": "false"
      },
      "name": "testabc",
      "namespace_id": 142,
      "repo_count": 0,
      "updated_at": "2021-02-19T08:23:28.519Z"
    }
  ],
  "total": 18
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
