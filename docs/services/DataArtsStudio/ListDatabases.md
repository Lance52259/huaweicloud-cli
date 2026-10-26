# ListDatabases

获取数据库列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{connection_id}}/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    数据所在空间的id值
  --connection_id
    required    string    path    数据连接id
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ListDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDatabases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前数据连接数据库记录数
  dw_id
    string    数据连接id
  databases.[N].database_name
    string    数据库名称
  databases.[N].description
    string    数据库描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "database_name": "dlcatalog_2fe5",
      "description": null
    },
    {
      "database_name": "dlcatalog_3e24",
      "description": null
    },
    {
      "database_name": "dlcatalog_677a",
      "description": null
    },
    {
      "database_name": "dlcatalog_86e4",
      "description": null
    },
    {
      "database_name": "dlcatalog_ced5",
      "description": null
    }
  ],
  "dw_id": "f6ce0c0de8f14ba8b7fbf23486b8ec16",
  "total_count": 21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
