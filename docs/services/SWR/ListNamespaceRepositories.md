# ListNamespaceRepositories

获取命名空间下所有制品仓库列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/repositories`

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
    required    string    path    所属命名空间名称
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --order_column
    optional    string    query    排序字段，支持created_at、updated_at，默认为created_at
  --order_type
    optional    string    query    排序方式，支持desc、asc，默认desc;order_column和order_type参数需要配套使用
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ListNamespaceRepositories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListNamespaceRepositories --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_column": "value",
    "order_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ListNamespaceRepositories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    仓库总数
  repositories.[N].id
    integer    仓库ID
  repositories.[N].name
    string    仓库名称
  repositories.[N].namespace_name
    string    命名空间名称
  repositories.[N].namespace_id
    integer    命名空间ID
  repositories.[N].tag_count
    integer    仓库内的制品版本数量
  repositories.[N].pull_count
    integer    被下载总次数
  repositories.[N].artifact_count
    integer    制品包总数
  repositories.[N].description
    string    描述
  repositories.[N].created_at
    string    创建时间
  repositories.[N].updated_at
    string    更新时间
  repositories.[N].tags.[N].key
    string    标签键，最大长度128个unicode字符。
  repositories.[N].tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "repositories": [
    {
      "artifact_count": 12,
      "created_at": "2020-09-19T01:39:58.326Z",
      "description": "test",
      "id": 158,
      "name": "ccccc/test",
      "namespace_id": 36,
      "pull_count": 12,
      "tag_count": 1,
      "updated_at": "2020-10-27T07:28:04.051Z"
    }
  ],
  "total": 1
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
