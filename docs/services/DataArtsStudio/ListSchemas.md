# ListSchemas

获取schemas,目前只有DWS和采用postgresql驱动的RDS数据源支持schema,请在调用前确认该数据源是否支持schema字段

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/{{connection_id}}/schemas`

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
  --database_name
    required    string    query    数据库名称
  --limit
    optional    string    query    数据条数限制
  --offset
    optional    string    query    偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ListSchemas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListSchemas --skeleton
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
    "database_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ListSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    当前数据连接schema记录数
  dw_id
    string    数据连接id
  database
    string    数据库名称
  schemas.[N].schema_name
    string    schema名称
  schemas.[N].description
    string    schema描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database": "postgres",
  "dw_id": "9b18c0ad6ef5404caef4e6cbaccdae6f",
  "schemas": [
    {
      "description": "",
      "schema_name": "dm_autotest"
    },
    {
      "description": "",
      "schema_name": "dbadmin"
    },
    {
      "description": "gs_roach_stop_backup",
      "schema_name": "public"
    },
    {
      "description": "",
      "schema_name": "schame"
    },
    {
      "description": "",
      "schema_name": "utl_file"
    },
    {
      "description": "",
      "schema_name": "utl_raw"
    }
  ],
  "total_count": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
