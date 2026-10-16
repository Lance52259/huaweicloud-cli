# PatchReviseAndUpdateLifecycleTemplate

batchReviseAndUpdate

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/LifecycleTemplate/batchReviseAndUpdate`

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
  --params.[N].creator
    optional    string    body    创建人
  --params.[N].customLinkSet.[N]
    optional    array<string>    body    关系实体名称集合，与workCopyType的值CUSTOM配合使用
  --params.[N].data.branch.createTime.date
    optional    integer    body    -
  --params.[N].data.branch.createTime.hours
    optional    integer    body    -
  --params.[N].data.branch.createTime.minutes
    optional    integer    body    -
  --params.[N].data.branch.createTime.month
    optional    integer    body    -
  --params.[N].data.branch.createTime.nanos
    optional    integer    body    -
  --params.[N].data.branch.createTime.seconds
    optional    integer    body    -
  --params.[N].data.branch.createTime.time
    optional    integer    body    -
  --params.[N].data.branch.createTime.year
    optional    integer    body    -
  --params.[N].data.branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.branch.id
    optional    integer    body    ID
  --params.[N].data.branch.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].data.branch.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].data.branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].data.branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].data.checkOutTime.date
    optional    integer    body    -
  --params.[N].data.checkOutTime.hours
    optional    integer    body    -
  --params.[N].data.checkOutTime.minutes
    optional    integer    body    -
  --params.[N].data.checkOutTime.month
    optional    integer    body    -
  --params.[N].data.checkOutTime.nanos
    optional    integer    body    -
  --params.[N].data.checkOutTime.seconds
    optional    integer    body    -
  --params.[N].data.checkOutTime.time
    optional    integer    body    -
  --params.[N].data.checkOutTime.year
    optional    integer    body    -
  --params.[N].data.checkOutUserName
    optional    string    body    检出用户名称
  --params.[N].data.createTime.date
    optional    integer    body    -
  --params.[N].data.createTime.hours
    optional    integer    body    -
  --params.[N].data.createTime.minutes
    optional    integer    body    -
  --params.[N].data.createTime.month
    optional    integer    body    -
  --params.[N].data.createTime.nanos
    optional    integer    body    -
  --params.[N].data.createTime.seconds
    optional    integer    body    -
  --params.[N].data.createTime.time
    optional    integer    body    -
  --params.[N].data.createTime.year
    optional    integer    body    -
  --params.[N].data.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.description
    optional    string    body    描述
  --params.[N].data.descriptionEn
    optional    string    body    英文描述
  --params.[N].data.extAttrMap
    optional    object    body    -
  --params.[N].data.extAttrs.[N].name
    optional    string    body    名称
  --params.[N].data.extAttrs.[N].value
    optional    object    body    值
  --params.[N].data.id
    optional    integer    body    ID
  --params.[N].data.kiaguid
    optional    string    body    关键信息资产ID
  --params.[N].data.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].data.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.date
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.hours
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.minutes
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.month
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.nanos
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.seconds
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.time
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].createTime.year
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.lifecyclePhaseList.[N].description
    optional    string    body    描述
  --params.[N].data.lifecyclePhaseList.[N].id
    optional    integer    body    ID
  --params.[N].data.lifecyclePhaseList.[N].kiaguid
    optional    string    body    关键信息资产ID
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.[N].data.lifecyclePhaseList.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.lifecyclePhaseList.[N].name
    optional    string    body    名称
  --params.[N].data.lifecyclePhaseList.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].data.lifecyclePhaseList.[N].order
    optional    integer    body    顺序
  --params.[N].data.lifecyclePhaseList.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].data.lifecyclePhaseList.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].data.lifecyclePhaseList.[N].state.clazz
    optional    string    body    类名称
  --params.[N].data.lifecyclePhaseList.[N].state.id
    optional    integer    body    ID
  --params.[N].data.lifecyclePhaseList.[N].stateMachine.[N]
    optional    array<object>    body    状态机
  --params.[N].data.master.category
    optional    string    body    分类
  --params.[N].data.master.createTime.date
    optional    integer    body    -
  --params.[N].data.master.createTime.hours
    optional    integer    body    -
  --params.[N].data.master.createTime.minutes
    optional    integer    body    -
  --params.[N].data.master.createTime.month
    optional    integer    body    -
  --params.[N].data.master.createTime.nanos
    optional    integer    body    -
  --params.[N].data.master.createTime.seconds
    optional    integer    body    -
  --params.[N].data.master.createTime.time
    optional    integer    body    -
  --params.[N].data.master.createTime.year
    optional    integer    body    -
  --params.[N].data.master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.master.disableFlag
    optional    boolean    body    失效标识
  --params.[N].data.master.disabledTime.date
    optional    integer    body    -
  --params.[N].data.master.disabledTime.hours
    optional    integer    body    -
  --params.[N].data.master.disabledTime.minutes
    optional    integer    body    -
  --params.[N].data.master.disabledTime.month
    optional    integer    body    -
  --params.[N].data.master.disabledTime.nanos
    optional    integer    body    -
  --params.[N].data.master.disabledTime.seconds
    optional    integer    body    -
  --params.[N].data.master.disabledTime.time
    optional    integer    body    -
  --params.[N].data.master.disabledTime.year
    optional    integer    body    -
  --params.[N].data.master.enabledTime.date
    optional    integer    body    -
  --params.[N].data.master.enabledTime.hours
    optional    integer    body    -
  --params.[N].data.master.enabledTime.minutes
    optional    integer    body    -
  --params.[N].data.master.enabledTime.month
    optional    integer    body    -
  --params.[N].data.master.enabledTime.nanos
    optional    integer    body    -
  --params.[N].data.master.enabledTime.seconds
    optional    integer    body    -
  --params.[N].data.master.enabledTime.time
    optional    integer    body    -
  --params.[N].data.master.enabledTime.year
    optional    integer    body    -
  --params.[N].data.master.id
    optional    integer    body    ID
  --params.[N].data.master.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].data.master.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].data.master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.master.name
    optional    string    body    名称
  --params.[N].data.master.nameEn
    optional    string    body    英文名称
  --params.[N].data.master.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].data.master.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].data.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].data.name
    optional    string    body    名称
  --params.[N].data.nameEn
    optional    string    body    英文名称
  --params.[N].data.needSetNullAttrs.[N]
    optional    array<string>    body    设置空值
  --params.[N].data.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].data.reserved.[N]
    optional    array<object>    body    保留字段
  --params.[N].data.securityLevel
    optional    string    body    安全级别
  --params.[N].masterId
    optional    integer    body    主对象ID
  --params.[N].modifier
    optional    string    body    更新人
  --params.[N].workCopyType
    optional    string    body    关系COPY类型，默认为全复制
  --params.[N].workingCopy
    optional    boolean    body    是否工作副本，默认值为：false
```

## 请求示例

1. 执行 `hcloud IDT PatchReviseAndUpdateLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT PatchReviseAndUpdateLifecycleTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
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
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT PatchReviseAndUpdateLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].branch.className
    string    类名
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
  [N].branch.rdmDeleteFlag
    integer    是否删除标识
  [N].branch.rdmExtensionType
    string    扩展类型
  [N].branch.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].branch.tenant.className
    string    类名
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
  [N].branch.tenant.kiaguid
    string    KIA密级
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
  [N].branch.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].branch.tenant.rdmExtensionType
    string    扩展类型
  [N].branch.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].branch.tenant.securityLevel
    string    安全密级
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
    string    类名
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
  [N].descriptionEn
    string    英文描述
  [N].extAttrMap
    object    -
  [N].extAttrs.[N].className
    string    类名
  [N].extAttrs.[N].createTime.date
    integer    -
  [N].extAttrs.[N].createTime.day
    integer    -
  [N].extAttrs.[N].createTime.hours
    integer    -
  [N].extAttrs.[N].createTime.minutes
    integer    -
  [N].extAttrs.[N].createTime.month
    integer    -
  [N].extAttrs.[N].createTime.nanos
    integer    -
  [N].extAttrs.[N].createTime.seconds
    integer    -
  [N].extAttrs.[N].createTime.time
    integer    -
  [N].extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].createTime.year
    integer    -
  [N].extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].id
    integer    ID
  [N].extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].name
    string    名称
  [N].extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.className
    string    类名
  [N].extAttrs.[N].tenant.code
    string    租户编码
  [N].extAttrs.[N].tenant.createTime.date
    integer    -
  [N].extAttrs.[N].tenant.createTime.day
    integer    -
  [N].extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.createTime.month
    integer    -
  [N].extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.createTime.time
    integer    -
  [N].extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.createTime.year
    integer    -
  [N].extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].extAttrs.[N].tenant.description
    string    描述
  [N].extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].extAttrs.[N].tenant.id
    integer    ID
  [N].extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].extAttrs.[N].tenant.name
    string    名称
  [N].extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].extAttrs.[N].type
    string    类型
  [N].extAttrs.[N].value
    object    值
  [N].id
    integer    ID
  [N].iteration
    integer    迭代版本
  [N].kiaguid
    string    KIA密级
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
    boolean    最新有效
  [N].latestIteration
    boolean    最新迭代
  [N].latestVersion
    boolean    最新版本
  [N].lifecyclePhaseList.[N].className
    string    类名
  [N].lifecyclePhaseList.[N].createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].description
    string    描述
  [N].lifecyclePhaseList.[N].id
    integer    ID
  [N].lifecyclePhaseList.[N].kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].name
    string    名称
  [N].lifecyclePhaseList.[N].order
    integer    顺序
  [N].lifecyclePhaseList.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].state.businessCode
    string    编码
  [N].lifecyclePhaseList.[N].state.className
    string    类名
  [N].lifecyclePhaseList.[N].state.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.description
    string    中文描述
  [N].lifecyclePhaseList.[N].state.descriptionEn
    string    英文描述
  [N].lifecyclePhaseList.[N].state.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.extAttrMap
    object    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].className
    string    类名
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].id
    integer    ID
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].name
    string    名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].tenant.securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].type
    string    类型
  [N].lifecyclePhaseList.[N].state.extAttrs.[N].value
    object    值
  [N].lifecyclePhaseList.[N].state.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.internalName
    string    内部名称
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.name
    string    中文名称
  [N].lifecyclePhaseList.[N].state.nameEn
    string    英文名称
  [N].lifecyclePhaseList.[N].state.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].state.tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].state.tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].state.tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].state.tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].state.tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].state.tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].state.tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].state.tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].state.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].state.tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].state.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].state.tenant.securityLevel
    string    安全密级
  [N].lifecyclePhaseList.[N].stateMachine.[N]
    array<object>    状态机
  [N].lifecyclePhaseList.[N].template.clazz
    string    类名称
  [N].lifecyclePhaseList.[N].template.id
    integer    ID
  [N].lifecyclePhaseList.[N].tenant.className
    string    类名
  [N].lifecyclePhaseList.[N].tenant.code
    string    租户编码
  [N].lifecyclePhaseList.[N].tenant.createTime.date
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.day
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.month
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.time
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].tenant.createTime.year
    integer    -
  [N].lifecyclePhaseList.[N].tenant.creator
    string    创建人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].tenant.dataSource
    string    租户使用的数据源名称
  [N].lifecyclePhaseList.[N].tenant.description
    string    描述
  [N].lifecyclePhaseList.[N].tenant.disableFlag
    boolean    失效标识
  [N].lifecyclePhaseList.[N].tenant.id
    integer    ID
  [N].lifecyclePhaseList.[N].tenant.kiaguid
    string    KIA密级
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.date
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.day
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.hours
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.minutes
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.month
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.nanos
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.seconds
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.time
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.timezoneOffset
    integer    -
  [N].lifecyclePhaseList.[N].tenant.lastUpdateTime.year
    integer    -
  [N].lifecyclePhaseList.[N].tenant.modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].lifecyclePhaseList.[N].tenant.name
    string    名称
  [N].lifecyclePhaseList.[N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].lifecyclePhaseList.[N].tenant.rdmExtensionType
    string    扩展类型
  [N].lifecyclePhaseList.[N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].lifecyclePhaseList.[N].tenant.securityLevel
    string    安全密级
  [N].master.businessCode
    string    编码
  [N].master.category
    string    分类
  [N].master.className
    string    类名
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
  [N].master.disableFlag
    boolean    失效标识
  [N].master.disabledTime.date
    integer    -
  [N].master.disabledTime.day
    integer    -
  [N].master.disabledTime.hours
    integer    -
  [N].master.disabledTime.minutes
    integer    -
  [N].master.disabledTime.month
    integer    -
  [N].master.disabledTime.nanos
    integer    -
  [N].master.disabledTime.seconds
    integer    -
  [N].master.disabledTime.time
    integer    -
  [N].master.disabledTime.timezoneOffset
    integer    -
  [N].master.disabledTime.year
    integer    -
  [N].master.enabledTime.date
    integer    -
  [N].master.enabledTime.day
    integer    -
  [N].master.enabledTime.hours
    integer    -
  [N].master.enabledTime.minutes
    integer    -
  [N].master.enabledTime.month
    integer    -
  [N].master.enabledTime.nanos
    integer    -
  [N].master.enabledTime.seconds
    integer    -
  [N].master.enabledTime.time
    integer    -
  [N].master.enabledTime.timezoneOffset
    integer    -
  [N].master.enabledTime.year
    integer    -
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
  [N].master.name
    string    名称
  [N].master.nameEn
    string    英文名称
  [N].master.rdmDeleteFlag
    integer    是否删除标识
  [N].master.rdmExtensionType
    string    扩展类型
  [N].master.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.className
    string    类名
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
  [N].master.tenant.kiaguid
    string    KIA密级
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
  [N].master.tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].master.tenant.rdmExtensionType
    string    扩展类型
  [N].master.tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].master.tenant.securityLevel
    string    安全密级
  [N].modifier
    string    修改人，格式为“工号+姓名”。例如：00000+张三。
  [N].name
    string    名称
  [N].nameEn
    string    英文名称
  [N].rdmDeleteFlag
    integer    是否删除标识
  [N].rdmExtensionType
    string    扩展类型
  [N].rdmVersion
    integer    系统版本，用于存储MONGO
  [N].reserved.[N]
    array<object>    保留字段
  [N].securityLevel
    string    安全密级
  [N].tenant.className
    string    类名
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
  [N].tenant.kiaguid
    string    KIA密级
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
  [N].tenant.rdmDeleteFlag
    integer    是否删除标识
  [N].tenant.rdmExtensionType
    string    扩展类型
  [N].tenant.rdmVersion
    integer    系统版本，用于存储MONGO
  [N].tenant.securityLevel
    string    安全密级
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
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
