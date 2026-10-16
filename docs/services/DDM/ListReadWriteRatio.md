# ListReadWriteRatio

查询指定时间段内在DDM实例的读写次数。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/read-write-ratio`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --curPage
    required    string    query    分页参数：起始值 [大于等于0] 。
  --endDate
    required    string    query    结束时间，UTC time，精确到毫秒。结束时间与开始时间，间隔不能超过1个月。
  --perPage
    required    string    query    分页参数：每页多少条。
  --startDate
    required    string    query    开始时间，UTC time，精确到毫秒。
```

## 请求示例

1. 执行 `hcloud DDM ListReadWriteRatio --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListReadWriteRatio --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "curPage": "value",
    "endDate": "value",
    "perPage": "value",
    "startDate": "value"
  }
}
```

```bash
hcloud DDM ListReadWriteRatio --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  totalRecord
    integer    DDM读写比例监控信息条数。
  readWriteRatioList.[N].schema
    string    逻辑库名称。
  readWriteRatioList.[N].table
    string    逻辑表名称。
  readWriteRatioList.[N].readCount
    string    读次数。
  readWriteRatioList.[N].writeCount
    string    写次数。
  readWriteRatioList.[N].relationTables
    string    关联表。
  readWriteRatioList.[N].lastUpdated
    string    最后执行时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "readWriteRatioList": [
    {
      "lastUpdated": "1619404869724",
      "readCount": "215",
      "relationTables": "xxxx",
      "schema": "xxxx",
      "table": "xxxx",
      "writeCount": "46"
    }
  ],
  "totalRecord": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
