# ListauthorizationInstance

根据数据实体ID和数据实例ID获取数据实例所有授权记录

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/instance/authorization/list`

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
  --principalId
    required    string    body    参与者ID
  --principalType
    required    string    body    参与者类型
```

## 请求示例

1. 执行 `hcloud IDT ListauthorizationInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListauthorizationInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "entityId": "value",
    "instanceId": "value",
    "principalId": "value",
    "principalType": "value"
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ListauthorizationInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].instanceId
    string    实例ID
  [N].operationCodes.[N]
    array<string>    操作码表
  [N].operations.[N].code
    string    编码,流水码编码生成器生成,具有唯一性
  [N].operations.[N].createTime.date
    integer    -
  [N].operations.[N].createTime.day
    integer    -
  [N].operations.[N].createTime.hours
    integer    -
  [N].operations.[N].createTime.minutes
    integer    -
  [N].operations.[N].createTime.month
    integer    -
  [N].operations.[N].createTime.nanos
    integer    -
  [N].operations.[N].createTime.seconds
    integer    -
  [N].operations.[N].createTime.time
    integer    -
  [N].operations.[N].createTime.timezoneOffset
    integer    -
  [N].operations.[N].createTime.year
    integer    -
  [N].operations.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三
  [N].operations.[N].description
    string    描述
  [N].operations.[N].id
    integer    ID
  [N].operations.[N].lastUpdateTime.date
    integer    -
  [N].operations.[N].lastUpdateTime.day
    integer    -
  [N].operations.[N].lastUpdateTime.hours
    integer    -
  [N].operations.[N].lastUpdateTime.minutes
    integer    -
  [N].operations.[N].lastUpdateTime.month
    integer    -
  [N].operations.[N].lastUpdateTime.nanos
    integer    -
  [N].operations.[N].lastUpdateTime.seconds
    integer    -
  [N].operations.[N].lastUpdateTime.time
    integer    -
  [N].operations.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].operations.[N].lastUpdateTime.year
    integer    -
  [N].operations.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三
  [N].operations.[N].name
    string    名称,具有唯一性
  [N].operations.[N].nameEn
    string    英文名称,具有唯一性
  [N].operations.[N].operations.[N]
    array<string>    此操作包含的操作
  [N].principalId
    string    主体ID
  [N].principalName
    string    主体名称
  [N].principalNameEn
    string    主体英文名称
  [N].principalType
    string    主体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
