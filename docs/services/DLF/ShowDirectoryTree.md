# ShowDirectoryTree

查询目录树

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/directory/tree`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --category
    optional    string    query    查询的目录节点类型.
  --directory_id
    optional    string    query    目录编号.
  --limit
    optional    integer    query    每页显示的条目数量.
  --name
    optional    string    query    目标元素名称.
  --offset
    optional    integer    query    查询偏移量.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLF ShowDirectoryTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLF ShowDirectoryTree --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "directory_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLF ShowDirectoryTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  parent_directory_id
    string    -
  directory_name
    string    -
  category_type
    string    -
  directory_id
    string    -
  paging
    boolean    -
  offset
    integer    -
  limit
    integer    -
  count
    integer    -
  elements.[N].type
    string    -
  elements.[N].parent_directory_id
    string    -
  elements.[N].name
    string    -
  elements.[N].element_id
    string    -
  elements.[N].owner
    string    -
  elements.[N].process_type
    string    -
  elements.[N].is_single_node_job
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
