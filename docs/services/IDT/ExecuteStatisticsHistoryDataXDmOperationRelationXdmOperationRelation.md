# ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation

statisticsHistoryData

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMOperationRelation/statisticsHistoryData`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": {
      "endTime": {
        "date": 0,
        "hours": 0,
        "minutes": 0,
        "month": 0,
        "nanos": 0,
        "seconds": 0,
        "time": 0,
        "year": 0
      },
      "startTime": {
        "date": 0,
        "hours": 0,
        "minutes": 0,
        "month": 0,
        "nanos": 0,
        "seconds": 0,
        "time": 0,
        "year": 0
      }
    }
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT ExecuteStatisticsHistoryDataXDmOperationRelationXdmOperationRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
