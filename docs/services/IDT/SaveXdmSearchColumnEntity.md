# SaveXdmSearchColumnEntity

save

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMSearchColumnEntity/save`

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
  --params.[N].attrDesc
    optional    string    body    字段属性描述
  --params.[N].attrName
    optional    string    body    模型属性名称
  --params.[N].attrType.cnName
    optional    string    body    -
  --params.[N].attrType.code
    optional    string    body    -
  --params.[N].attrType.enName
    optional    string    body    -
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
  --params.[N].datamodelVersionId
    optional    string    body    数据模型版本id
  --params.[N].description
    optional    string    body    描述
  --params.[N].displayUsage
    optional    boolean    body    是否用于展示
  --params.[N].dmVersionName
    optional    string    body    数据模型/关系实体名称
  --params.[N].holderType.cnName
    optional    string    body    -
  --params.[N].holderType.code
    optional    string    body    -
  --params.[N].holderType.enName
    optional    string    body    -
  --params.[N].id
    optional    integer    body    ID
  --params.[N].indexName
    optional    string    body    索引字段名称
  --params.[N].indexType.cnName
    optional    string    body    -
  --params.[N].indexType.code
    optional    string    body    -
  --params.[N].indexType.enName
    optional    string    body    -
  --params.[N].isExtendAttr
    optional    boolean    body    是否扩展属性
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
  --params.[N].matchType.cnName
    optional    string    body    -
  --params.[N].matchType.code
    optional    string    body    -
  --params.[N].matchType.enName
    optional    string    body    -
  --params.[N].modifier
    optional    string    body    修改人，格式为“工号+姓名”。例如：00000+张三
  --params.[N].name
    optional    string    body    名称
  --params.[N].needSetNullAttrs.[N]
    optional    array<string>    body    设置NULL值
  --params.[N].rdmExtensionType
    optional    string    body    扩展类型
  --params.[N].searchServDefineVersion.clazz
    optional    string    body    类名称
  --params.[N].searchServDefineVersion.id
    optional    integer    body    ID
  --params.[N].searchUsage
    optional    boolean    body    是否用于搜索
  --params.[N].securityLevel
    optional    string    body    安全级别
  --params.[N].segMothod.[N].cnName
    optional    string    body    -
  --params.[N].segMothod.[N].code
    optional    string    body    -
  --params.[N].segMothod.[N].enName
    optional    string    body    -
  --params.[N].segOption.cnName
    optional    string    body    -
  --params.[N].segOption.code
    optional    string    body    -
  --params.[N].segOption.enName
    optional    string    body    -
  --params.[N].tenant.clazz
    optional    string    body    类名称
  --params.[N].tenant.id
    optional    integer    body    ID
  --params.[N].treeId
    optional    string    body    祖先节点到当前节点的链路标识
```

## 请求示例

1. 执行 `hcloud IDT SaveXdmSearchColumnEntity --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT SaveXdmSearchColumnEntity --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": [
      {
        "attrDesc": "value",
        "attrName": "value",
        "attrType": {
          "cnName": "value",
          "code": "value",
          "enName": "value"
        },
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
        "datamodelVersionId": "value",
        "description": "value",
        "displayUsage": true,
        "dmVersionName": "value",
        "holderType": {
          "cnName": "value",
          "code": "value",
          "enName": "value"
        },
        "id": 1,
        "indexName": "value",
        "indexType": {
          "cnName": "value",
          "code": "value",
          "enName": "value"
        },
        "isExtendAttr": true,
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
        "matchType": {
          "cnName": "value",
          "code": "value",
          "enName": "value"
        },
        "modifier": "value",
        "name": "value",
        "needSetNullAttrs": [
          {}
        ],
        "rdmExtensionType": "value",
        "searchServDefineVersion": {
          "clazz": "value",
          "id": 1
        },
        "searchUsage": true,
        "securityLevel": "value",
        "segMothod": [
          {
            "cnName": "value",
            "code": "value",
            "enName": "value"
          }
        ],
        "segOption": {
          "cnName": "value",
          "code": "value",
          "enName": "value"
        },
        "tenant": {
          "clazz": "value",
          "id": 1
        },
        "treeId": "value"
      }
    ]
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT SaveXdmSearchColumnEntity --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
