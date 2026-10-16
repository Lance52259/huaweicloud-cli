# ListEventSchemaVersions

查询事件模型版本列表

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/schemas/{{schema_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --schema_id
    required    string    path    指定查询的事件模型ID
  --limit
    optional    integer    query    每页显示的条目数量，不能小于1或大于1000
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量不能小于0
  --sort
    optional    string    query    指定查询排序
  --version
    optional    string    query    指定查询的事件模型版本号
```

## 请求示例

1. 执行 `hcloud EG ListEventSchemaVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EG ListEventSchemaVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "schema_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "version": "value"
  }
}
```

```bash
hcloud EG ListEventSchemaVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本页数量
  items.[N].id
    string    事件模型版本ID
  items.[N].version
    integer    事件模型版本号
  items.[N].created_time
    string    创建时间
  items.[N].updated_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "id": "6f70e150-f20c-4c22-85aa-78ceecd52b98",
      "updated_time": "2021-12-09 09:00:00",
      "version": 1
    }
  ],
  "size": 1,
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
