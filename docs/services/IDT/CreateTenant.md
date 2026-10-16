# CreateTenant

create

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/Tenant/create`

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
  --params.code
    optional    string    body    租户编码
  --params.createTime.date
    optional    integer    body    -
  --params.createTime.hours
    optional    integer    body    -
  --params.createTime.minutes
    optional    integer    body    -
  --params.createTime.month
    optional    integer    body    -
  --params.createTime.nanos
    optional    integer    body    -
  --params.createTime.seconds
    optional    integer    body    -
  --params.createTime.time
    optional    integer    body    -
  --params.createTime.year
    optional    integer    body    -
  --params.creator
    optional    string    body    创建者
  --params.dataSource
    optional    string    body    租户使用的数据源名称
  --params.description
    optional    string    body    注释
  --params.disableFlag
    optional    boolean    body    失效标识
  --params.id
    optional    integer    body    ID
  --params.kiaguid
    optional    string    body    关键信息资产ID
  --params.lastUpdateTime.date
    optional    integer    body    -
  --params.lastUpdateTime.hours
    optional    integer    body    -
  --params.lastUpdateTime.minutes
    optional    integer    body    -
  --params.lastUpdateTime.month
    optional    integer    body    -
  --params.lastUpdateTime.nanos
    optional    integer    body    -
  --params.lastUpdateTime.seconds
    optional    integer    body    -
  --params.lastUpdateTime.time
    optional    integer    body    -
  --params.lastUpdateTime.year
    optional    integer    body    -
  --params.modifier
    optional    string    body    修改人
  --params.name
    optional    string    body    名称
  --params.rdmExtensionType
    optional    string    body    扩展类型
  --params.securityLevel
    optional    string    body    安全级别
  --params.tenant.clazz
    optional    string    body    类名称
  --params.tenant.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT CreateTenant --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CreateTenant --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "code": "value",
      "createTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "creator": "value",
      "dataSource": "value",
      "description": "value",
      "disableFlag": true,
      "id": 1,
      "kiaguid": "value",
      "lastUpdateTime": {
        "date": 1,
        "hours": 1,
        "minutes": 1,
        "month": 1,
        "nanos": 1,
        "seconds": 1,
        "time": 1,
        "year": 1
      },
      "modifier": "value",
      "name": "value",
      "rdmExtensionType": "value",
      "securityLevel": "value",
      "tenant": {
        "clazz": "value",
        "id": 1
      }
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT CreateTenant --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  className
    string    类名
  code
    string    租户编码
  createTime.date
    integer    -
  createTime.day
    integer    -
  createTime.hours
    integer    -
  createTime.minutes
    integer    -
  createTime.month
    integer    -
  createTime.nanos
    integer    -
  createTime.seconds
    integer    -
  createTime.time
    integer    -
  createTime.timezoneOffset
    integer    -
  createTime.year
    integer    -
  creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  dataSource
    string    租户使用的数据源名称
  description
    string    描述
  disableFlag
    boolean    失效标识
  id
    integer    ID
  kiaguid
    string    KIA密级
  lastUpdateTime.date
    integer    -
  lastUpdateTime.day
    integer    -
  lastUpdateTime.hours
    integer    -
  lastUpdateTime.minutes
    integer    -
  lastUpdateTime.month
    integer    -
  lastUpdateTime.nanos
    integer    -
  lastUpdateTime.seconds
    integer    -
  lastUpdateTime.time
    integer    -
  lastUpdateTime.timezoneOffset
    integer    -
  lastUpdateTime.year
    integer    -
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  securityLevel
    string    安全密级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "className": "string",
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
  "dataSource": "DefaultDataSource",
  "description": "string",
  "disableFlag": false,
  "id": 0,
  "kiaguid": "string",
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
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "securityLevel": "string",
  "tenant": null
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
