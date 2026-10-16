# Updateauthorization

根据对象入参更新数据实例授权记录

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/instance/authorization/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --entityId
    required    string    body    数据实体ID
  --instanceId
    required    string    body    数据实例ID
  --operationCodes.[N]
    required    array<string>    body    操作类型编码
  --principalId
    required    string    body    参与者ID
  --principalType
    required    string    body    参与者类型
```

## 请求示例

1. 执行 `hcloud IDT Updateauthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT Updateauthorization --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "entityId": "value",
    "instanceId": "value",
    "operationCodes": [
      {}
    ],
    "principalId": "value",
    "principalType": "value"
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT Updateauthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instanceId
    string    实例ID
  operationCodes.[N]
    array<string>    操作码表
  operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  operations.[N].createTime.date
    integer    -
  operations.[N].createTime.day
    integer    -
  operations.[N].createTime.hours
    integer    -
  operations.[N].createTime.minutes
    integer    -
  operations.[N].createTime.month
    integer    -
  operations.[N].createTime.nanos
    integer    -
  operations.[N].createTime.seconds
    integer    -
  operations.[N].createTime.time
    integer    -
  operations.[N].createTime.timezoneOffset
    integer    -
  operations.[N].createTime.year
    integer    -
  operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  operations.[N].description
    string    描述
  operations.[N].id
    integer    ID
  operations.[N].lastUpdateTime.date
    integer    -
  operations.[N].lastUpdateTime.day
    integer    -
  operations.[N].lastUpdateTime.hours
    integer    -
  operations.[N].lastUpdateTime.minutes
    integer    -
  operations.[N].lastUpdateTime.month
    integer    -
  operations.[N].lastUpdateTime.nanos
    integer    -
  operations.[N].lastUpdateTime.seconds
    integer    -
  operations.[N].lastUpdateTime.time
    integer    -
  operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  operations.[N].lastUpdateTime.year
    integer    -
  operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  operations.[N].name
    string    名称,具有唯一性
  operations.[N].nameEn
    string    英文名称,具有唯一性
  operations.[N].operations.[N]
    array<string>    此操作包含的操作
  principalId
    string    主体ID
  principalName
    string    主体名称
  principalNameEn
    string    主体英文名称
  principalType
    string    主体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instanceId": "string",
  "operationCodes": [
    "string"
  ],
  "operations": [
    {
      "code": "string",
      "createTime": {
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
      "creator": "string",
      "description": "string",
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
      "nameEn": "string",
      "operations": [
        "string"
      ]
    }
  ],
  "principalId": "string",
  "principalName": "string",
  "principalNameEn": "string",
  "principalType": "ALL"
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
