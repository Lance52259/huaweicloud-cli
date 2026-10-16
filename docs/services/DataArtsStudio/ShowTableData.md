# ShowTableData

表数据预览，展示10条数据，该接口功能处于邀测阶段，后续将随功能公测将逐步开放。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datamap/entities/guid/{{guid}}/preview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --guid
    required    string    path    资产guid，获取方法请参见[数据资产guid](dataartsstudio_02_0351.xml)。
  --data_connection_id
    optional    string    query    数据连接id。
  --database
    optional    string    query    db名称。
  --queue
    optional    string    query    队列名称。
  --schema
    optional    string    query    schema名称。
  --source_type
    optional    string    query    数据源类型。
  --table
    optional    string    query    table名称。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ShowTableData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowTableData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "guid": "value",
    "project_id": "value"
  },
  "query": {
    "data_connection_id": "value",
    "database": "value",
    "queue": "value",
    "schema": "value",
    "source_type": "value",
    "table": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowTableData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rows.[N].[N]
    array<object>    表中数据信息
  schema.[N]
    array<object>    字段信息列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows": null,
  "schema": [
    {
      "name": "string"
    },
    {
      "school": "string"
    },
    {
      "id": "int"
    },
    {
      "address": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
