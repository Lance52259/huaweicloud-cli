# ShowAllVersionsXdmSearchServDefine

getAllVersions

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefine/getAllVersions`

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
    optional    integer    query    当前页
  --endIndex
    optional    integer    query    结束索引
  --maxPageSize
    optional    integer    query    最大分页数
  --pageSize
    optional    integer    query    每页大小
  --startIndex
    optional    integer    query    起始索引
  --totalPages
    optional    integer    query    总页数
  --totalRows
    optional    integer    query    总行数
  --applicationId
    optional    string    body    应用ID
  --params.masterId
    optional    integer    body    父模型ID
  --params.version
    optional    string    body    版本对象
```

## 请求示例

1. 执行 `hcloud IDT ShowAllVersionsXdmSearchServDefine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ShowAllVersionsXdmSearchServDefine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "masterId": 1,
      "version": "value"
    }
  },
  "path": {
    "appName": "value"
  },
  "query": {
    "curPage": 1,
    "endIndex": 1,
    "maxPageSize": 1,
    "pageSize": 1,
    "startIndex": 1,
    "totalPages": 1,
    "totalRows": 1
  }
}
```

```bash
hcloud IDT ShowAllVersionsXdmSearchServDefine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].branch.className
    string    类名称
  [N].branch.createTime.date
    integer    -
  [N].branch.createTime.day
    integer    -
  [N].branch.createTime.hours
    integer    -
  [N].branch.createTime.minutes
    integer    -
  [N].branch.createTime.month
    integer    -
  [N].branch.createTime.nanos
    integer    -
  [N].branch.createTime.seconds
    integer    -
  [N].branch.createTime.time
    integer    -
  [N].branch.createTime.timezoneOffset
    integer    -
  [N].branch.createTime.year
    integer    -
  [N].branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.id
    integer    ID
  [N].branch.lastUpdateTime.date
    integer    -
  [N].branch.lastUpdateTime.day
    integer    -
  [N].branch.lastUpdateTime.hours
    integer    -
  [N].branch.lastUpdateTime.minutes
    integer    -
  [N].branch.lastUpdateTime.month
    integer    -
  [N].branch.lastUpdateTime.nanos
    integer    -
  [N].branch.lastUpdateTime.seconds
    integer    -
  [N].branch.lastUpdateTime.time
    integer    -
  [N].branch.lastUpdateTime.timezoneOffset
    integer    -
  [N].branch.lastUpdateTime.year
    integer    -
  [N].branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.rdmExtensionType
    string    扩展类型
  [N].branch.tenant.className
    string    类名称
  [N].branch.tenant.code
    string    租户编码
  [N].branch.tenant.createTime.date
    integer    -
  [N].branch.tenant.createTime.day
    integer    -
  [N].branch.tenant.createTime.hours
    integer    -
  [N].branch.tenant.createTime.minutes
    integer    -
  [N].branch.tenant.createTime.month
    integer    -
  [N].branch.tenant.createTime.nanos
    integer    -
  [N].branch.tenant.createTime.seconds
    integer    -
  [N].branch.tenant.createTime.time
    integer    -
  [N].branch.tenant.createTime.timezoneOffset
    integer    -
  [N].branch.tenant.createTime.year
    integer    -
  [N].branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.tenant.dataSource
    string    租户使用的数据源名称
  [N].branch.tenant.description
    string    描述
  [N].branch.tenant.disableFlag
    boolean    失效标识
  [N].branch.tenant.id
    integer    ID
  [N].branch.tenant.lastUpdateTime.date
    integer    -
  [N].branch.tenant.lastUpdateTime.day
    integer    -
  [N].branch.tenant.lastUpdateTime.hours
    integer    -
  [N].branch.tenant.lastUpdateTime.minutes
    integer    -
  [N].branch.tenant.lastUpdateTime.month
    integer    -
  [N].branch.tenant.lastUpdateTime.nanos
    integer    -
  [N].branch.tenant.lastUpdateTime.seconds
    integer    -
  [N].branch.tenant.lastUpdateTime.time
    integer    -
  [N].branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].branch.tenant.lastUpdateTime.year
    integer    -
  [N].branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].branch.tenant.name
    string    名称
  [N].branch.tenant.rdmExtensionType
    string    扩展类型
  [N].branch.version
    string    大版本号
  [N].checkOutTime.date
    integer    -
  [N].checkOutTime.day
    integer    -
  [N].checkOutTime.hours
    integer    -
  [N].checkOutTime.minutes
    integer    -
  [N].checkOutTime.month
    integer    -
  [N].checkOutTime.nanos
    integer    -
  [N].checkOutTime.seconds
    integer    -
  [N].checkOutTime.time
    integer    -
  [N].checkOutTime.timezoneOffset
    integer    -
  [N].checkOutTime.year
    integer    -
  [N].checkOutUserName
    string    检出人
  [N].className
    string    类名称
  [N].createTime.date
    integer    -
  [N].createTime.day
    integer    -
  [N].createTime.hours
    integer    -
  [N].createTime.minutes
    integer    -
  [N].createTime.month
    integer    -
  [N].createTime.nanos
    integer    -
  [N].createTime.seconds
    integer    -
  [N].createTime.time
    integer    -
  [N].createTime.timezoneOffset
    integer    -
  [N].createTime.year
    integer    -
  [N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].description
    string    描述
  [N].disableFlag
    boolean    失效标识
  [N].id
    integer    ID
  [N].iteration
    integer    迭代版本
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
  [N].latest
    boolean    最新对象
  [N].latestIteration
    boolean    最新迭代版本
  [N].latestVersion
    boolean    最新版本
  [N].master.className
    string    类名称
  [N].master.createTime.date
    integer    -
  [N].master.createTime.day
    integer    -
  [N].master.createTime.hours
    integer    -
  [N].master.createTime.minutes
    integer    -
  [N].master.createTime.month
    integer    -
  [N].master.createTime.nanos
    integer    -
  [N].master.createTime.seconds
    integer    -
  [N].master.createTime.time
    integer    -
  [N].master.createTime.timezoneOffset
    integer    -
  [N].master.createTime.year
    integer    -
  [N].master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.id
    integer    ID
  [N].master.lastUpdateTime.date
    integer    -
  [N].master.lastUpdateTime.day
    integer    -
  [N].master.lastUpdateTime.hours
    integer    -
  [N].master.lastUpdateTime.minutes
    integer    -
  [N].master.lastUpdateTime.month
    integer    -
  [N].master.lastUpdateTime.nanos
    integer    -
  [N].master.lastUpdateTime.seconds
    integer    -
  [N].master.lastUpdateTime.time
    integer    -
  [N].master.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.lastUpdateTime.year
    integer    -
  [N].master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.rdmExtensionType
    string    扩展类型
  [N].master.tenant.className
    string    类名称
  [N].master.tenant.code
    string    租户编码
  [N].master.tenant.createTime.date
    integer    -
  [N].master.tenant.createTime.day
    integer    -
  [N].master.tenant.createTime.hours
    integer    -
  [N].master.tenant.createTime.minutes
    integer    -
  [N].master.tenant.createTime.month
    integer    -
  [N].master.tenant.createTime.nanos
    integer    -
  [N].master.tenant.createTime.seconds
    integer    -
  [N].master.tenant.createTime.time
    integer    -
  [N].master.tenant.createTime.timezoneOffset
    integer    -
  [N].master.tenant.createTime.year
    integer    -
  [N].master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.dataSource
    string    租户使用的数据源名称
  [N].master.tenant.description
    string    描述
  [N].master.tenant.disableFlag
    boolean    失效标识
  [N].master.tenant.id
    integer    ID
  [N].master.tenant.lastUpdateTime.date
    integer    -
  [N].master.tenant.lastUpdateTime.day
    integer    -
  [N].master.tenant.lastUpdateTime.hours
    integer    -
  [N].master.tenant.lastUpdateTime.minutes
    integer    -
  [N].master.tenant.lastUpdateTime.month
    integer    -
  [N].master.tenant.lastUpdateTime.nanos
    integer    -
  [N].master.tenant.lastUpdateTime.seconds
    integer    -
  [N].master.tenant.lastUpdateTime.time
    integer    -
  [N].master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].master.tenant.lastUpdateTime.year
    integer    -
  [N].master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].master.tenant.name
    string    名称
  [N].master.tenant.rdmExtensionType
    string    扩展类型
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].rdmExtensionType
    string    扩展类型
  [N].tenant.className
    string    类名称
  [N].tenant.code
    string    租户编码
  [N].tenant.createTime.date
    integer    -
  [N].tenant.createTime.day
    integer    -
  [N].tenant.createTime.hours
    integer    -
  [N].tenant.createTime.minutes
    integer    -
  [N].tenant.createTime.month
    integer    -
  [N].tenant.createTime.nanos
    integer    -
  [N].tenant.createTime.seconds
    integer    -
  [N].tenant.createTime.time
    integer    -
  [N].tenant.createTime.timezoneOffset
    integer    -
  [N].tenant.createTime.year
    integer    -
  [N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].tenant.dataSource
    string    租户使用的数据源名称
  [N].tenant.description
    string    描述
  [N].tenant.disableFlag
    boolean    失效标识
  [N].tenant.id
    integer    ID
  [N].tenant.lastUpdateTime.date
    integer    -
  [N].tenant.lastUpdateTime.day
    integer    -
  [N].tenant.lastUpdateTime.hours
    integer    -
  [N].tenant.lastUpdateTime.minutes
    integer    -
  [N].tenant.lastUpdateTime.month
    integer    -
  [N].tenant.lastUpdateTime.nanos
    integer    -
  [N].tenant.lastUpdateTime.seconds
    integer    -
  [N].tenant.lastUpdateTime.time
    integer    -
  [N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].tenant.lastUpdateTime.year
    integer    -
  [N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].tenant.name
    string    名称
  [N].tenant.rdmExtensionType
    string    扩展类型
  [N].version
    string    版本号
  [N].versionCode
    integer    业务版本内码
  [N].workingCopy
    boolean    是否已检出
  [N].workingState.alias
    string    -
  [N].workingState.cnName
    string    中文名称
  [N].workingState.code
    string    编码
  [N].workingState.enName
    string    英文名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "branch": {
      "className": "string",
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
      "rdmExtensionType": "string",
      "tenant": {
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
        "rdmExtensionType": "string",
        "tenant": null
      },
      "version": "string"
    },
    "checkOutTime": {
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
    "checkOutUserName": "string",
    "className": "string",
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
    "disableFlag": false,
    "id": 0,
    "iteration": 0,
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
    "latest": true,
    "latestIteration": true,
    "latestVersion": true,
    "master": {
      "className": "string",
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
      "rdmExtensionType": "string",
      "tenant": {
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
        "rdmExtensionType": "string",
        "tenant": null
      }
    },
    "modifier": "string",
    "name": "string",
    "rdmExtensionType": "string",
    "tenant": {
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
      "rdmExtensionType": "string",
      "tenant": null
    },
    "version": "string",
    "versionCode": 0,
    "workingCopy": true,
    "workingState": {
      "alias": "string",
      "cnName": "string",
      "code": "string",
      "enName": "string"
    }
  }
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
