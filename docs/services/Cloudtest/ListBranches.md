# ListBranches

获取分支列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/branches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量，最大支持200条
  --offset
    required    integer    query    起始偏移量，表示从此偏移量开始查询， offset大于等于0，小于等于20000
  --sort_field
    optional    string    query    排序字段
  --sort_type
    optional    string    query    排序方式
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListBranches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListBranches --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListBranches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  project_id
    string    项目ID
  values.[N].id
    string    分支ID
  values.[N].type
    string    资源类型
  values.[N].author
    string    创建人
  values.[N].name
    string    名称
  values.[N].region
    string    区域
  values.[N].last_modifier
    string    最后修改人
  values.[N].last_modified
    string    最后修改时间
  values.[N].last_modified_timestamp
    integer    修改时间时间戳
  values.[N].creation_date
    string    创建时间
  values.[N].creation_date_timestamp
    integer    创建时间时间戳
  values.[N].author_name
    string    创建人名称
  values.[N].is_base_branch
    integer    是否为基线分支。0表示不是基线分支，1表示是基线分支。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project_id": "efdb403066474ab08836b9eeaaa23bca",
  "total": 1,
  "values": [
    {
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "tester",
      "creation_date": "2023-07-20 02:17:01",
      "creation_date_timestamp": 1660617231016,
      "id": "001s16gt6q5",
      "is_base_branch": 0,
      "last_modified": "2023-07-20 02:17:01",
      "last_modified_timestamp": 1660617231016,
      "last_modifier": "张三",
      "name": "名称",
      "region": "cn-north-7",
      "type": "TestVersion"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
