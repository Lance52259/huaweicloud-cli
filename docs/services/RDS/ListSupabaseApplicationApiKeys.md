# ListSupabaseApplicationApiKeys

分页查询ApiKey元数据。列表不含明文。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/{{application_id}}/supabase/api-keys`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --application_id
    required    string    path    -
  --end_created_time
    optional    string    query    -
  --id
    optional    string    query    -
  --limit
    optional    integer    query    -
  --name
    optional    string    query    -
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    -
  --sort_key
    optional    string    query    -
  --start_created_time
    optional    string    query    -
  --status
    optional    string    query    -
  --type
    optional    string    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListSupabaseApplicationApiKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSupabaseApplicationApiKeys --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_created_time": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start_created_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListSupabaseApplicationApiKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    array    -
  data.created_time
    integer    -
  data.created_user
    string    -
  data.id
    string    -
  data.name
    string    -
  data.remark
    string    -
  data.status
    string    -
  data.type
    string    -
  data.updated_time
    integer    -
  data.updated_user
    string    -
  total_count
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "created_time": 0,
      "created_user": "string",
      "id": "string",
      "name": "string",
      "remark": "string",
      "status": "normal",
      "type": "publishable",
      "updated_time": 0,
      "updated_user": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
