# ListApplications

查询应用。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/applications`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    required    integer    query    分页查询每页显示的条目数量
  --code
    optional    string    query    应用code
  --id_list
    optional    array<string>    query    id列表
  --marker
    optional    string    query    分页参数，上一页请求最后一个id
  --name_like
    optional    string    query    应用名称模糊匹配
  --parent_id
    optional    string    query    parent id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC ListApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListApplications --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "code": "value",
    "id_list": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name_like": "value",
    "parent_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC ListApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].id
    string    应用id
  data.[N].name
    string    应用名称
  data.[N].code
    string    应用code
  data.[N].domain_id
    string    租户id
  data.[N].parent_id
    string    父节点id
  data.[N].description
    string    描述信息
  data.[N].path
    string    应用path路径，由应用id用.拼接
  data.[N].is_collection
    boolean    是否为收藏应用
  data.[N].create_time
    string    创建时间
  data.[N].update_time
    string    修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "code": "string",
      "description": "description",
      "domain_id": "string",
      "id": "string",
      "name": "COC",
      "parent_id": "string",
      "path": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
