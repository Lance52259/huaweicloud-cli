# ExecuteReviseAndUpdateLifecycleTemplate

reviseAndUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecycleTemplate/reviseAndUpdate`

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
  --params.creator
    optional    string    body    创建人
  --params.customLinkSet.[N]
    optional    array<string>    body    关系实体名称集合，与workCopyType的值CUSTOM配合使用
  --params.data.branch.createTime.date
    optional    integer    body    -
  --params.data.branch.createTime.hours
    optional    integer    body    -
  --params.data.branch.createTime.minutes
    optional    integer    body    -
  --params.data.branch.createTime.month
    optional    integer    body    -
  --params.data.branch.createTime.nanos
    optional    integer    body    -
  --params.data.branch.createTime.seconds
    optional    integer    body    -
  --params.data.branch.createTime.time
    optional    integer    body    -
  --params.data.branch.createTime.year
    optional    integer    body    -
  --params.data.branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.branch.id
    optional    integer    body    ID
  --params.data.branch.lastUpdateTime.date
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.month
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.time
    optional    integer    body    -
  --params.data.branch.lastUpdateTime.year
    optional    integer    body    -
  --params.data.branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.checkOutTime.date
    optional    integer    body    -
  --params.data.checkOutTime.hours
    optional    integer    body    -
  --params.data.checkOutTime.minutes
    optional    integer    body    -
  --params.data.checkOutTime.month
    optional    integer    body    -
  --params.data.checkOutTime.nanos
    optional    integer    body    -
  --params.data.checkOutTime.seconds
    optional    integer    body    -
  --params.data.checkOutTime.time
    optional    integer    body    -
  --params.data.checkOutTime.year
    optional    integer    body    -
  --params.data.checkOutUserName
    optional    string    body    检出用户名称
  --params.data.createTime.date
    optional    integer    body    -
  --params.data.createTime.hours
    optional    integer    body    -
  --params.data.createTime.minutes
    optional    integer    body    -
  --params.data.createTime.month
    optional    integer    body    -
  --params.data.createTime.nanos
    optional    integer    body    -
  --params.data.createTime.seconds
    optional    integer    body    -
  --params.data.createTime.time
    optional    integer    body    -
  --params.data.createTime.year
    optional    integer    body    -
  --params.data.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.description
    optional    string    body    描述
  --params.data.descriptionEn
    optional    string    body    英文描述
  --params.data.extAttrMap
    optional    object    body    -
  --params.data.extAttrs.[N].name
    optional    string    body    名称
  --params.data.extAttrs.[N].value
    optional    object    body    值
  --params.data.id
    optional    integer    body    ID
  --params.data.kiaguid
    optional    string    body    关键信息资产ID
  --params.data.lastUpdateTime.date
    optional    integer    body    -
  --params.data.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.lastUpdateTime.month
    optional    integer    body    -
  --params.data.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.lastUpdateTime.time
    optional    integer    body    -
  --params.data.lastUpdateTime.year
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.date
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.hours
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.minutes
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.month
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.nanos
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.seconds
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.time
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].createTime.year
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.lifecyclePhaseList.[N].description
    optional    string    body    描述
  --params.data.lifecyclePhaseList.[N].id
    optional    integer    body    ID
  --params.data.lifecyclePhaseList.[N].kiaguid
    optional    string    body    关键信息资产ID
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.data.lifecyclePhaseList.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.lifecyclePhaseList.[N].name
    optional    string    body    名称
  --params.data.lifecyclePhaseList.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.lifecyclePhaseList.[N].order
    optional    integer    body    顺序
  --params.data.lifecyclePhaseList.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.data.lifecyclePhaseList.[N].securityLevel
    optional    string    body    安全级别
  --params.data.lifecyclePhaseList.[N].state.clazz
    optional    string    body    类名称
  --params.data.lifecyclePhaseList.[N].state.id
    optional    integer    body    ID
  --params.data.lifecyclePhaseList.[N].stateMachine.[N]
    optional    array<object>    body    状态机
  --params.data.master.category
    optional    string    body    分类
  --params.data.master.createTime.date
    optional    integer    body    -
  --params.data.master.createTime.hours
    optional    integer    body    -
  --params.data.master.createTime.minutes
    optional    integer    body    -
  --params.data.master.createTime.month
    optional    integer    body    -
  --params.data.master.createTime.nanos
    optional    integer    body    -
  --params.data.master.createTime.seconds
    optional    integer    body    -
  --params.data.master.createTime.time
    optional    integer    body    -
  --params.data.master.createTime.year
    optional    integer    body    -
  --params.data.master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.data.master.disableFlag
    optional    boolean    body    失效标识
  --params.data.master.disabledTime.date
    optional    integer    body    -
  --params.data.master.disabledTime.hours
    optional    integer    body    -
  --params.data.master.disabledTime.minutes
    optional    integer    body    -
  --params.data.master.disabledTime.month
    optional    integer    body    -
  --params.data.master.disabledTime.nanos
    optional    integer    body    -
  --params.data.master.disabledTime.seconds
    optional    integer    body    -
  --params.data.master.disabledTime.time
    optional    integer    body    -
  --params.data.master.disabledTime.year
    optional    integer    body    -
  --params.data.master.enabledTime.date
    optional    integer    body    -
  --params.data.master.enabledTime.hours
    optional    integer    body    -
  --params.data.master.enabledTime.minutes
    optional    integer    body    -
  --params.data.master.enabledTime.month
    optional    integer    body    -
  --params.data.master.enabledTime.nanos
    optional    integer    body    -
  --params.data.master.enabledTime.seconds
    optional    integer    body    -
  --params.data.master.enabledTime.time
    optional    integer    body    -
  --params.data.master.enabledTime.year
    optional    integer    body    -
  --params.data.master.id
    optional    integer    body    ID
  --params.data.master.lastUpdateTime.date
    optional    integer    body    -
  --params.data.master.lastUpdateTime.hours
    optional    integer    body    -
  --params.data.master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.data.master.lastUpdateTime.month
    optional    integer    body    -
  --params.data.master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.data.master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.data.master.lastUpdateTime.time
    optional    integer    body    -
  --params.data.master.lastUpdateTime.year
    optional    integer    body    -
  --params.data.master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.master.name
    optional    string    body    名称
  --params.data.master.nameEn
    optional    string    body    英文名称
  --params.data.master.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.master.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.data.name
    optional    string    body    名称
  --params.data.nameEn
    optional    string    body    英文名称
  --params.data.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.data.rdmExtensionType
    optional    string    body    扩展类型
  --params.data.reserved.[N]
    optional    array<object>    body    保留字段
  --params.data.securityLevel
    optional    string    body    安全级别
  --params.masterId
    optional    integer    body    主对象ID
  --params.modifier
    optional    string    body    更新人
  --params.workCopyType
    optional    string    body    关系COPY类型，默认为全复制
  --params.workingCopy
    optional    boolean    body    是否工作副本，默认值为：false
```

## 请求示例

1. 执行 `hcloud IDT ExecuteReviseAndUpdateLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ExecuteReviseAndUpdateLifecycleTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "creator": "value",
      "customLinkSet": [
        {}
      ],
      "data": {
        "branch": {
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
          "id": 1,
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
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "value"
        },
        "checkOutTime": {
          "date": 1,
          "hours": 1,
          "minutes": 1,
          "month": 1,
          "nanos": 1,
          "seconds": 1,
          "time": 1,
          "year": 1
        },
        "checkOutUserName": "value",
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
        "description": "value",
        "descriptionEn": "value",
        "extAttrMap": "value",
        "extAttrs": [
          {
            "name": "value",
            "value": "value"
          }
        ],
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
        "lifecyclePhaseList": [
          {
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
            "description": "value",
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
            "needSetNullAttrs": [
              {}
            ],
            "order": 1,
            "rdmExtensionType": "value",
            "securityLevel": "value",
            "state": {
              "clazz": "value",
              "id": 1
            },
            "stateMachine": [
              {}
            ]
          }
        ],
        "master": {
          "category": "value",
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
          "disableFlag": true,
          "disabledTime": {
            "date": 1,
            "hours": 1,
            "minutes": 1,
            "month": 1,
            "nanos": 1,
            "seconds": 1,
            "time": 1,
            "year": 1
          },
          "enabledTime": {
            "date": 1,
            "hours": 1,
            "minutes": 1,
            "month": 1,
            "nanos": 1,
            "seconds": 1,
            "time": 1,
            "year": 1
          },
          "id": 1,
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
          "nameEn": "value",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "value"
        },
        "modifier": "value",
        "name": "value",
        "nameEn": "value",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "value",
        "reserved": [
          {}
        ],
        "securityLevel": "value"
      },
      "masterId": 1,
      "modifier": "value",
      "workCopyType": "value",
      "workingCopy": true
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ExecuteReviseAndUpdateLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  branch.className
    string    类名
  branch.createTime.date
    integer    -
  branch.createTime.day
    integer    -
  branch.createTime.hours
    integer    -
  branch.createTime.minutes
    integer    -
  branch.createTime.month
    integer    -
  branch.createTime.nanos
    integer    -
  branch.createTime.seconds
    integer    -
  branch.createTime.time
    integer    -
  branch.createTime.timezoneOffset
    integer    -
  branch.createTime.year
    integer    -
  branch.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  branch.id
    integer    ID
  branch.lastUpdateTime.date
    integer    -
  branch.lastUpdateTime.day
    integer    -
  branch.lastUpdateTime.hours
    integer    -
  branch.lastUpdateTime.minutes
    integer    -
  branch.lastUpdateTime.month
    integer    -
  branch.lastUpdateTime.nanos
    integer    -
  branch.lastUpdateTime.seconds
    integer    -
  branch.lastUpdateTime.time
    integer    -
  branch.lastUpdateTime.timezoneOffset
    integer    -
  branch.lastUpdateTime.year
    integer    -
  branch.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  branch.rdmDeleteFlag
    integer    是否删除标识
  branch.rdmExtensionType
    string    扩展类型
  branch.rdmVersion
    integer    系统版本，用于存储MONGO
  branch.tenant.className
    string    类名
  branch.tenant.code
    string    租户编码
  branch.tenant.createTime.date
    integer    -
  branch.tenant.createTime.day
    integer    -
  branch.tenant.createTime.hours
    integer    -
  branch.tenant.createTime.minutes
    integer    -
  branch.tenant.createTime.month
    integer    -
  branch.tenant.createTime.nanos
    integer    -
  branch.tenant.createTime.seconds
    integer    -
  branch.tenant.createTime.time
    integer    -
  branch.tenant.createTime.timezoneOffset
    integer    -
  branch.tenant.createTime.year
    integer    -
  branch.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  branch.tenant.dataSource
    string    租户使用的数据源名称
  branch.tenant.description
    string    描述
  branch.tenant.disableFlag
    boolean    失效标识
  branch.tenant.id
    integer    ID
  branch.tenant.kiaguid
    string    KIA密级
  branch.tenant.lastUpdateTime.date
    integer    -
  branch.tenant.lastUpdateTime.day
    integer    -
  branch.tenant.lastUpdateTime.hours
    integer    -
  branch.tenant.lastUpdateTime.minutes
    integer    -
  branch.tenant.lastUpdateTime.month
    integer    -
  branch.tenant.lastUpdateTime.nanos
    integer    -
  branch.tenant.lastUpdateTime.seconds
    integer    -
  branch.tenant.lastUpdateTime.time
    integer    -
  branch.tenant.lastUpdateTime.timezoneOffset
    integer    -
  branch.tenant.lastUpdateTime.year
    integer    -
  branch.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  branch.tenant.name
    string    名称
  branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  branch.tenant.rdmExtensionType
    string    扩展类型
  branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  branch.tenant.securityLevel
    string    安全密级
  branch.version
    string    大版本号
  checkOutTime.date
    integer    -
  checkOutTime.day
    integer    -
  checkOutTime.hours
    integer    -
  checkOutTime.minutes
    integer    -
  checkOutTime.month
    integer    -
  checkOutTime.nanos
    integer    -
  checkOutTime.seconds
    integer    -
  checkOutTime.time
    integer    -
  checkOutTime.timezoneOffset
    integer    -
  checkOutTime.year
    integer    -
  checkOutUserName
    string    检出人
  className
    string    类名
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
  description
    string    描述
  descriptionEn
    string    英文描述
  extAttrMap
    object    -
  extAttrs.[N].className
    string    类名
  extAttrs.[N].createTime.date
    integer    -
  extAttrs.[N].createTime.day
    integer    -
  extAttrs.[N].createTime.hours
    integer    -
  extAttrs.[N].createTime.minutes
    integer    -
  extAttrs.[N].createTime.month
    integer    -
  extAttrs.[N].createTime.nanos
    integer    -
  extAttrs.[N].createTime.seconds
    integer    -
  extAttrs.[N].createTime.time
    integer    -
  extAttrs.[N].createTime.timezoneOffset
    integer    -
  extAttrs.[N].createTime.year
    integer    -
  extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].id
    integer    ID
  extAttrs.[N].lastUpdateTime.date
    integer    -
  extAttrs.[N].lastUpdateTime.day
    integer    -
  extAttrs.[N].lastUpdateTime.hours
    integer    -
  extAttrs.[N].lastUpdateTime.minutes
    integer    -
  extAttrs.[N].lastUpdateTime.month
    integer    -
  extAttrs.[N].lastUpdateTime.nanos
    integer    -
  extAttrs.[N].lastUpdateTime.seconds
    integer    -
  extAttrs.[N].lastUpdateTime.time
    integer    -
  extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].lastUpdateTime.year
    integer    -
  extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].name
    string    名称
  extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].rdmExtensionType
    string    扩展类型
  extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.className
    string    类名
  extAttrs.[N].tenant.code
    string    租户编码
  extAttrs.[N].tenant.createTime.date
    integer    -
  extAttrs.[N].tenant.createTime.day
    integer    -
  extAttrs.[N].tenant.createTime.hours
    integer    -
  extAttrs.[N].tenant.createTime.minutes
    integer    -
  extAttrs.[N].tenant.createTime.month
    integer    -
  extAttrs.[N].tenant.createTime.nanos
    integer    -
  extAttrs.[N].tenant.createTime.seconds
    integer    -
  extAttrs.[N].tenant.createTime.time
    integer    -
  extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.createTime.year
    integer    -
  extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  extAttrs.[N].tenant.description
    string    描述
  extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  extAttrs.[N].tenant.id
    integer    ID
  extAttrs.[N].tenant.kiaguid
    string    KIA密级
  extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  extAttrs.[N].tenant.name
    string    名称
  extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  extAttrs.[N].tenant.securityLevel
    string    安全密级
  extAttrs.[N].type
    string    类型
  extAttrs.[N].value
    object    值
  id
    integer    ID
  iteration
    integer    迭代版本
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
  latest
    boolean    最新有效
  latestIteration
    boolean    最新迭代
  latestVersion
    boolean    最新版本
  lifecyclePhaseList.[N].className
    string    类名
  lifecyclePhaseList.[N].createTime.date
    integer    -
  lifecyclePhaseList.[N].createTime.day
    integer    -
  lifecyclePhaseList.[N].createTime.hours
    integer    -
  lifecyclePhaseList.[N].createTime.minutes
    integer    -
  lifecyclePhaseList.[N].createTime.month
    integer    -
  lifecyclePhaseList.[N].createTime.nanos
    integer    -
  lifecyclePhaseList.[N].createTime.seconds
    integer    -
  lifecyclePhaseList.[N].createTime.time
    integer    -
  lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].createTime.year
    integer    -
  lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].description
    string    描述
  lifecyclePhaseList.[N].id
    integer    ID
  lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].name
    string    名称
  lifecyclePhaseList.[N].order
    integer    顺序
  lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].securityLevel
    string    安全密级
  lifecyclePhaseList.[N].state.businessCode
    string    编码
  lifecyclePhaseList.[N].state.className
    string    类名
  lifecyclePhaseList.[N].state.createTime.date
    integer    -
  lifecyclePhaseList.[N].state.createTime.day
    integer    -
  lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.createTime.month
    integer    -
  lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.createTime.time
    integer    -
  lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.createTime.year
    integer    -
  lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.description
    string    中文描述
  lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  lifecyclePhaseList.[N].state.extAttrMap
    object    -
  lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  lifecyclePhaseList.[N].state.id
    integer    ID
  lifecyclePhaseList.[N].state.internalName
    string    内部名称
  lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.name
    string    中文名称
  lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].state.tenant.className
    string    类名
  lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  lifecyclePhaseList.[N].state.tenant.description
    string    描述
  lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].state.tenant.name
    string    名称
  lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  lifecyclePhaseList.[N].template.clazz
    string    类名称
  lifecyclePhaseList.[N].template.id
    integer    ID
  lifecyclePhaseList.[N].tenant.className
    string    类名
  lifecyclePhaseList.[N].tenant.code
    string    租户编码
  lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  lifecyclePhaseList.[N].tenant.description
    string    描述
  lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  lifecyclePhaseList.[N].tenant.id
    integer    ID
  lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  lifecyclePhaseList.[N].tenant.name
    string    名称
  lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  master.businessCode
    string    编码
  master.category
    string    分类
  master.className
    string    类名
  master.createTime.date
    integer    -
  master.createTime.day
    integer    -
  master.createTime.hours
    integer    -
  master.createTime.minutes
    integer    -
  master.createTime.month
    integer    -
  master.createTime.nanos
    integer    -
  master.createTime.seconds
    integer    -
  master.createTime.time
    integer    -
  master.createTime.timezoneOffset
    integer    -
  master.createTime.year
    integer    -
  master.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.disableFlag
    boolean    失效标识
  master.disabledTime.date
    integer    -
  master.disabledTime.day
    integer    -
  master.disabledTime.hours
    integer    -
  master.disabledTime.minutes
    integer    -
  master.disabledTime.month
    integer    -
  master.disabledTime.nanos
    integer    -
  master.disabledTime.seconds
    integer    -
  master.disabledTime.time
    integer    -
  master.disabledTime.timezoneOffset
    integer    -
  master.disabledTime.year
    integer    -
  master.enabledTime.date
    integer    -
  master.enabledTime.day
    integer    -
  master.enabledTime.hours
    integer    -
  master.enabledTime.minutes
    integer    -
  master.enabledTime.month
    integer    -
  master.enabledTime.nanos
    integer    -
  master.enabledTime.seconds
    integer    -
  master.enabledTime.time
    integer    -
  master.enabledTime.timezoneOffset
    integer    -
  master.enabledTime.year
    integer    -
  master.id
    integer    ID
  master.lastUpdateTime.date
    integer    -
  master.lastUpdateTime.day
    integer    -
  master.lastUpdateTime.hours
    integer    -
  master.lastUpdateTime.minutes
    integer    -
  master.lastUpdateTime.month
    integer    -
  master.lastUpdateTime.nanos
    integer    -
  master.lastUpdateTime.seconds
    integer    -
  master.lastUpdateTime.time
    integer    -
  master.lastUpdateTime.timezoneOffset
    integer    -
  master.lastUpdateTime.year
    integer    -
  master.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.name
    string    名称
  master.nameEn
    string    英文名称
  master.rdmDeleteFlag
    integer    是否删除标识
  master.rdmExtensionType
    string    扩展类型
  master.rdmVersion
    integer    系统版本，用于存储MONGO
  master.tenant.className
    string    类名
  master.tenant.code
    string    租户编码
  master.tenant.createTime.date
    integer    -
  master.tenant.createTime.day
    integer    -
  master.tenant.createTime.hours
    integer    -
  master.tenant.createTime.minutes
    integer    -
  master.tenant.createTime.month
    integer    -
  master.tenant.createTime.nanos
    integer    -
  master.tenant.createTime.seconds
    integer    -
  master.tenant.createTime.time
    integer    -
  master.tenant.createTime.timezoneOffset
    integer    -
  master.tenant.createTime.year
    integer    -
  master.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  master.tenant.dataSource
    string    租户使用的数据源名称
  master.tenant.description
    string    描述
  master.tenant.disableFlag
    boolean    失效标识
  master.tenant.id
    integer    ID
  master.tenant.kiaguid
    string    KIA密级
  master.tenant.lastUpdateTime.date
    integer    -
  master.tenant.lastUpdateTime.day
    integer    -
  master.tenant.lastUpdateTime.hours
    integer    -
  master.tenant.lastUpdateTime.minutes
    integer    -
  master.tenant.lastUpdateTime.month
    integer    -
  master.tenant.lastUpdateTime.nanos
    integer    -
  master.tenant.lastUpdateTime.seconds
    integer    -
  master.tenant.lastUpdateTime.time
    integer    -
  master.tenant.lastUpdateTime.timezoneOffset
    integer    -
  master.tenant.lastUpdateTime.year
    integer    -
  master.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  master.tenant.name
    string    名称
  master.tenant.rdmDeleteFlag
    integer    是否删除标识
  master.tenant.rdmExtensionType
    string    扩展类型
  master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  master.tenant.securityLevel
    string    安全密级
  modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  name
    string    名称
  nameEn
    string    英文名称
  rdmDeleteFlag
    integer    是否删除标识
  rdmExtensionType
    string    扩展类型
  rdmVersion
    integer    系统版本，用于存储MONGO
  reserved.[N]
    array<object>    保留字段
  securityLevel
    string    安全密级
  tenant.className
    string    类名
  tenant.code
    string    租户编码
  tenant.createTime.date
    integer    -
  tenant.createTime.day
    integer    -
  tenant.createTime.hours
    integer    -
  tenant.createTime.minutes
    integer    -
  tenant.createTime.month
    integer    -
  tenant.createTime.nanos
    integer    -
  tenant.createTime.seconds
    integer    -
  tenant.createTime.time
    integer    -
  tenant.createTime.timezoneOffset
    integer    -
  tenant.createTime.year
    integer    -
  tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  tenant.dataSource
    string    租户使用的数据源名称
  tenant.description
    string    描述
  tenant.disableFlag
    boolean    失效标识
  tenant.id
    integer    ID
  tenant.kiaguid
    string    KIA密级
  tenant.lastUpdateTime.date
    integer    -
  tenant.lastUpdateTime.day
    integer    -
  tenant.lastUpdateTime.hours
    integer    -
  tenant.lastUpdateTime.minutes
    integer    -
  tenant.lastUpdateTime.month
    integer    -
  tenant.lastUpdateTime.nanos
    integer    -
  tenant.lastUpdateTime.seconds
    integer    -
  tenant.lastUpdateTime.time
    integer    -
  tenant.lastUpdateTime.timezoneOffset
    integer    -
  tenant.lastUpdateTime.year
    integer    -
  tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  tenant.name
    string    名称
  tenant.rdmDeleteFlag
    integer    是否删除标识
  tenant.rdmExtensionType
    string    扩展类型
  tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  tenant.securityLevel
    string    安全密级
  version
    string    版本号
  versionCode
    integer    业务版本内码
  workingCopy
    boolean    是否已检出
  workingState.alias
    string    -
  workingState.cnName
    string    中文名称
  workingState.code
    string    编码
  workingState.enName
    string    英文名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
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
  "descriptionEn": "string",
  "extAttrMap": {},
  "extAttrs": [
    {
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
      "name": "string",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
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
      },
      "type": "string",
      "value": {}
    }
  ],
  "id": 0,
  "iteration": 0,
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
  "latest": true,
  "latestIteration": true,
  "latestVersion": true,
  "lifecyclePhaseList": [
    {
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
      "order": 0,
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "string",
      "rdmVersion": 0,
      "securityLevel": "string",
      "state": {
        "businessCode": "string",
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
        "descriptionEn": "string",
        "disableFlag": false,
        "extAttrMap": {},
        "extAttrs": [
          {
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
            "name": "string",
            "rdmDeleteFlag": 0,
            "rdmExtensionType": "string",
            "rdmVersion": 0,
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
            },
            "type": "string",
            "value": {}
          }
        ],
        "id": 0,
        "internalName": "string",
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
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "string",
        "rdmVersion": 0,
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
      },
      "stateMachine": [
        {}
      ],
      "template": {
        "clazz": "string",
        "id": 0
      },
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
    }
  ],
  "master": {
    "businessCode": "string",
    "category": "string",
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
    "disableFlag": false,
    "disabledTime": {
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
    "enabledTime": {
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
    "rdmDeleteFlag": 0,
    "rdmExtensionType": "string",
    "rdmVersion": 0,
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
  },
  "modifier": "string",
  "name": "string",
  "nameEn": "string",
  "rdmDeleteFlag": 0,
  "rdmExtensionType": "string",
  "rdmVersion": 0,
  "reserved": [
    {}
  ],
  "securityLevel": "string",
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
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
