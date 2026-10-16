# ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation

statisticsHistoryData

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMOperationRelation/statisticsHistoryData`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.endTime.date
    optional    integer    body    -
  --params.endTime.hours
    optional    integer    body    -
  --params.endTime.minutes
    optional    integer    body    -
  --params.endTime.month
    optional    integer    body    -
  --params.endTime.nanos
    optional    integer    body    -
  --params.endTime.seconds
    optional    integer    body    -
  --params.endTime.time
    optional    integer    body    -
  --params.endTime.year
    optional    integer    body    -
  --params.startTime.date
    optional    integer    body    -
  --params.startTime.hours
    optional    integer    body    -
  --params.startTime.minutes
    optional    integer    body    -
  --params.startTime.month
    optional    integer    body    -
  --params.startTime.nanos
    optional    integer    body    -
  --params.startTime.seconds
    optional    integer    body    -
  --params.startTime.time
    optional    integer    body    -
  --params.startTime.year
    optional    integer    body    -
```

## 请求示例

1. 执行 `hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "endTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "startTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      }
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  createCount
    integer    新增统计记录数
  deleteCount
    integer    删除统计记录数
  logicalDeleteCount
    integer    软删除统计记录数
  updateCount
    integer    更新统计记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "createCount": 0,
  "deleteCount": 0,
  "logicalDeleteCount": 0,
  "updateCount": 0
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
