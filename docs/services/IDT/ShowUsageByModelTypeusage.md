# ShowUsageByModelTypeusage

根据入参查询对象的被模型引用情况

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/EXADefinition/usage/model/{{pageSize}}/{{curPage}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --curPage
    required    integer    path    当前页
  --pageSize
    required    integer    path    每页大小
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.id
    optional    integer    body    扩展属性id
  --params.modelType
    optional    string    body    模型类型
  --params.orderBy
    optional    string    body    排序的字段
  --params.sort
    optional    string    body    排序的方式：升序/降序
```

## 请求示例

1. 执行 `hcloud IDT ShowUsageByModelTypeusage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ShowUsageByModelTypeusage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "id": 1,
      "modelType": "value",
      "orderBy": "value",
      "sort": "value"
    }
  },
  "path": {
    "appName": "value",
    "curPage": 1,
    "pageSize": 1
  },
  "query": {
    "endIndex": 1,
    "maxPageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT ShowUsageByModelTypeusage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].businessCode
    string    业务编码
  [N].description
    string    中文描述
  [N].descriptionEn
    string    英文描述
  [N].disableFlag
    boolean    是否生效
  [N].entityNumber
    string    实体编码
  [N].id
    integer    ID
  [N].lastUpdateTime.date
    integer    -
  [N].lastUpdateTime.day
    integer    -
  [N].lastUpdateTime.hours
    integer    -
  [N].lastUpdateTime.minutes
    integer    -
  [N].lastUpdateTime.month
    integer    -
  [N].lastUpdateTime.nanos
    integer    -
  [N].lastUpdateTime.seconds
    integer    -
  [N].lastUpdateTime.time
    integer    -
  [N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lastUpdateTime.year
    integer    -
  [N].modifier
    string    更新者
  [N].name
    string    中文名称
  [N].nameEn
    string    英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "businessCode": "string",
    "description": "string",
    "descriptionEn": "string",
    "disableFlag": true,
    "entityNumber": "string",
    "id": 0,
    "lastUpdateTime": {
      "date": 0,
      "day": 0,
      "hours": 0,
      "minutes": 0,
      "month": 0,
      "nanos": 0,
      "seconds": 0,
      "time": 0,
      "timezoneOffset": 0,
      "year": 0
    },
    "modifier": "string",
    "name": "string",
    "nameEn": "string"
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
