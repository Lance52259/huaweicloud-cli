# SaveXdmSearchServDefine

save

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchServDefine/save`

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
  --params.[N].branch.createTime.date
    optional    integer    body    -
  --params.[N].branch.createTime.hours
    optional    integer    body    -
  --params.[N].branch.createTime.minutes
    optional    integer    body    -
  --params.[N].branch.createTime.month
    optional    integer    body    -
  --params.[N].branch.createTime.nanos
    optional    integer    body    -
  --params.[N].branch.createTime.seconds
    optional    integer    body    -
  --params.[N].branch.createTime.time
    optional    integer    body    -
  --params.[N].branch.createTime.year
    optional    integer    body    -
  --params.[N].branch.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].branch.id
    optional    integer    body    ID
  --params.[N].branch.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].branch.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].branch.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].branch.needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].branch.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].branch.tenant.clazz
    optional    string    body    类名称
  --params.[N].branch.tenant.id
    optional    integer    body    ID
  --params.[N].checkOutTime.date
    optional    integer    body    -
  --params.[N].checkOutTime.hours
    optional    integer    body    -
  --params.[N].checkOutTime.minutes
    optional    integer    body    -
  --params.[N].checkOutTime.month
    optional    integer    body    -
  --params.[N].checkOutTime.nanos
    optional    integer    body    -
  --params.[N].checkOutTime.seconds
    optional    integer    body    -
  --params.[N].checkOutTime.time
    optional    integer    body    -
  --params.[N].checkOutTime.year
    optional    integer    body    -
  --params.[N].checkOutUserName
    optional    string    body    检出人
  --params.[N].createTime.date
    optional    integer    body    -
  --params.[N].createTime.hours
    optional    integer    body    -
  --params.[N].createTime.minutes
    optional    integer    body    -
  --params.[N].createTime.month
    optional    integer    body    -
  --params.[N].createTime.nanos
    optional    integer    body    -
  --params.[N].createTime.seconds
    optional    integer    body    -
  --params.[N].createTime.time
    optional    integer    body    -
  --params.[N].createTime.year
    optional    integer    body    -
  --params.[N].creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].description
    optional    string    body    描述
  --params.[N].descriptionEn
    optional    string    body    英文描述
  --params.[N].disableFlag
    optional    boolean    body    失效标识
  --params.[N].dmentityVersion
    optional    string    body    对应typedefinition中的entityversion
  --params.[N].dmentityVersionName
    optional    string    body    实体名称
  --params.[N].esindexId
    optional    string    body    es索引id，配置灵犀搜索后返回的索引id
  --params.[N].graphId
    optional    string    body    关联图id
  --params.[N].id
    optional    integer    body    ID
  --params.[N].kiaguid
    optional    string    body    KIA密级
  --params.[N].lastUpdateTime.date
    optional    integer    body    -
  --params.[N].lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].lastUpdateTime.month
    optional    integer    body    -
  --params.[N].lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].lastUpdateTime.time
    optional    integer    body    -
  --params.[N].lastUpdateTime.year
    optional    integer    body    -
  --params.[N].lifecycleState.clazz
    optional    string    body    类名称
  --params.[N].lifecycleState.id
    optional    integer    body    ID
  --params.[N].lifecycleTemplate.clazz
    optional    string    body    类名称
  --params.[N].lifecycleTemplate.id
    optional    integer    body    ID
  --params.[N].master.createTime.date
    optional    integer    body    -
  --params.[N].master.createTime.hours
    optional    integer    body    -
  --params.[N].master.createTime.minutes
    optional    integer    body    -
  --params.[N].master.createTime.month
    optional    integer    body    -
  --params.[N].master.createTime.nanos
    optional    integer    body    -
  --params.[N].master.createTime.seconds
    optional    integer    body    -
  --params.[N].master.createTime.time
    optional    integer    body    -
  --params.[N].master.createTime.year
    optional    integer    body    -
  --params.[N].master.creator
    optional    string    body    创建人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].master.id
    optional    integer    body    ID
  --params.[N].master.lastUpdateTime.date
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.hours
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.minutes
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.month
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.nanos
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.seconds
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.time
    optional    integer    body    -
  --params.[N].master.lastUpdateTime.year
    optional    integer    body    -
  --params.[N].master.modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].master.needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].master.rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].master.servNumber
    optional    string    body    服务编码
  --params.[N].master.tenant.clazz
    optional    string    body    类名称
  --params.[N].master.tenant.id
    optional    integer    body    ID
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].nameEn
    optional    string    body    英文名称
  --params.[N].needRefresh
    optional    boolean    body    是否需要更新
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].owner
    optional    string    body    服务拥有者
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].step
    optional    integer    body    链路的第几步
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].workingCopy
    optional    boolean    body    是否工作副本，默认值为：false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IDT SaveXdmSearchServDefine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveXdmSearchServDefine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "string",
    "params": [
      {
        "branch": {
          "createTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "creator": "string",
          "id": 0,
          "lastUpdateTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "modifier": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string",
          "tenant": {
            "clazz": "string",
            "id": 0
          }
        },
        "checkOutTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "checkOutUserName": "string",
        "createTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "creator": "string",
        "description": "string",
        "descriptionEn": "string",
        "disableFlag": false,
        "dmentityVersion": "string",
        "dmentityVersionName": "string",
        "esindexId": "string",
        "graphId": "string",
        "id": 0,
        "kiaguid": "string",
        "lastUpdateTime": {
          "date": 0,
          "hours": 0,
          "minutes": 0,
          "month": 0,
          "nanos": 0,
          "seconds": 0,
          "time": 0,
          "year": 0
        },
        "lifecycleState": {
          "clazz": "string",
          "id": 0
        },
        "lifecycleTemplate": {
          "clazz": "string",
          "id": 0
        },
        "master": {
          "createTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "creator": "string",
          "id": 0,
          "lastUpdateTime": {
            "date": 0,
            "hours": 0,
            "minutes": 0,
            "month": 0,
            "nanos": 0,
            "seconds": 0,
            "time": 0,
            "year": 0
          },
          "modifier": "string",
          "needSetNullAttrs": [
            {}
          ],
          "rdmExtensionType": "string",
          "servNumber": "string",
          "tenant": {
            "clazz": "string",
            "id": 0
          }
        },
        "modifier": "string",
        "name": "string",
        "nameEn": "string",
        "needRefresh": false,
        "needSetNullAttrs": [
          {}
        ],
        "owner": "string",
        "rdmExtensionType": "string",
        "securityLevel": "string",
        "step": 0,
        "tenant": {
          "clazz": "string",
          "id": 0
        },
        "workingCopy": true
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IDT SaveXdmSearchServDefine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    integer    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
0
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
