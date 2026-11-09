# ListAiApplications

查询AI应用列表，含应用状态和关联PG实例信息。删除应用前通常先调此接口定位目标。支持按type过滤Supabase应用。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-application/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    -
  --enable_ssl
    optional    boolean    query    按是否开启SSL查询。
  --end_created_time
    optional    string    query    -
  --id
    optional    string    query    按应用ID查询。
  --limit
    optional    integer    query    -
  --managed_instance_id
    optional    string    query    按关联PG实例ID查询。
  --managed_instance_name
    optional    string    query    按关联PG实例名称查询。
  --mode
    optional    string    query    按部署模式查询。
  --name
    optional    string    query    按应用名称查询。
  --offset
    optional    integer    query    -
  --sort_dir
    optional    string    query    -
  --sort_key
    optional    string    query    -
  --start_created_time
    optional    string    query    -
  --status
    optional    string    query    按状态查询。
  --type
    optional    string    query    按应用类型查询。Supabase传supabase。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListAiApplications --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListAiApplications --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enable_ssl": true,
    "end_created_time": "value",
    "id": "value",
    "limit": 1,
    "managed_instance_id": "value",
    "managed_instance_name": "value",
    "mode": "value",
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
hcloud RDS ListAiApplications --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    array    -
  data.id
    string    -
  data.managed_instance_id
    string    关联的PG实例ID。
  data.name
    string    -
  data.status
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
      "id": "string",
      "managed_instance_id": "string",
      "name": "string",
      "status": "string"
    }
  ],
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
