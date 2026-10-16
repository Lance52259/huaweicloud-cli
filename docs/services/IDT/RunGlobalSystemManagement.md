# RunGlobalSystemManagement

该API用于管理系统管理API。

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/publicservices/rdm/basic/api/v1/api-explorer/global-system-management-apis/{{type}}/{{method}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    租户ID。
  --appName
    required    string    path    应用名称。
  --method
    required    string    path    API名称，根据不同的type，支持的API名称不同。
    
    用户可在应用运行态下的“全量数据服务”中查看实体名称，具体操作请参见[查看API](https://support.huaweicloud.com/usermanual-idt/idt_usermanual_0246.html)。
  --type
    required    string    path    系统管理API的类型，包含：
    - AccessService：数据实例鉴权
    - BaseLine：XDM基线对象
    - BaseLineLink：基线对象与被基线对象的关系
    - ClassificationNode：分类管理
    - ClassificationNodeGroup：分类节点的分组
    - entity_authorization：数据实体授权
    - DataModelManagement：实体信息管理
    - DimensionBaseAttr：维度属性映射模型
    - EXADefinition：属性库管理
    - EXADefinitionLink：属性值与属性库关系表
    - file：文件管理
    - Folder：文件夹
    - FolderedLink：文件夹内容
    - instance_authorization：数据实例授权
    - LegalValue：合法值
    - LegalValueType：合法值类型
    - LifecycleBusinessOperation：生命周期业务操作
    - LifecycleOperation：生命周期操作类型
    - LifecyclePhase：生命周期阶段
    - LifecycleState：生命周期状态
    - LifecycleTemplate：生命周期模板
    - LifecycleTemplateLink：生命周期模板与实体模型的关系
    - LinkxSyncTask：Linkx同步任务
    - MeasuringUnit：计量单位
    - tag：标签
    - taggroup：标签分组
    - TagLink：标签与对象关系
    - Tenant：租户
    - TypeDefinition：类型定义
    - TypeDefinitionInheritLink：类型定义模型继承关系
    - UnitType：单位类型
    - XDMAspect：特征点
    - XDMFolderAndPolicySetRelation：权限管理功能与策略集关系
    - XDMOperationRelation：操作关系
    - XDMPermission：权限
    - XDMPermissionAssignment：权限分配
    - XDMPermissionAttribute：XDM权限属性
    - XDMPermissionOperation：权限操作
    - XDMPolicy：策略
    - XDMPolicyRule：规则
    - XDMPolicySet：策略集
    - XDMPrincipalRelationOperationHistory：参与者关系的操作历史记录
    - XDMRole：角色
    - XDMRoleMember：角色成员
    - XDMSearchColumnEntity：索引字段宽表
    - XDMSearchServDefineMaster：搜索服务定义
    - XDMSearchServDefineAPI：搜索服务API
    - XDMSearchServRelationLog：关联模型图记录
    - XDMTeam：团队
    - XDMTeamAndFolderRelation：权限管理功能与团队关系
    - XDMTeamAndTeamRoleRelation：团队与团队角色关系
    - XDMTeamAndTeamRoleRelationMember：团队里的团队角色成员关系
    - XDMTeamRole：团队角色
    - XDMUser：用户管理
    - XDMUserGroup：用户群组
    - XDMUserGroupMember：用户组成员
    - customservice：服务编排
  --
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud IDT RunGlobalSystemManagement --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT RunGlobalSystemManagement --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "appName": "value",
    "method": "value",
    "type": "value"
  }
}
```

```bash
hcloud IDT RunGlobalSystemManagement --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].result
    string    Result Sample
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "applicationId": "string",
  "params": {
    "aclEntry": "string",
    "businessCode": "string",
    "createTime": "2023-05-05 19:58:19",
    "creator": "string",
    "description": "string",
    "descriptionEn": "string",
    "disableFlag": true,
    "extAttrMap": {},
    "extAttrs": [
      {
        "name": "string",
        "value": {}
      }
    ],
    "id": 0,
    "lastUpdateTime": "2023-05-05 19:58:19",
    "modifier": "string",
    "name": "string",
    "nameEn": "string",
    "parentNode": {
      "clazz": "string",
      "id": 0
    },
    "rdmExtensionType": "string",
    "tenant": null,
    "type": "string"
  }
}
```
### 成功响应示例（HTTP 201）

```json
{
  "data": [
    {
      "aclEntry": null,
      "businessCode": "FL00000010",
      "className": "Folder",
      "createTime": "2023-05-05T12:32:49.642+0000",
      "creator": "test1 3c03e719256a427eb9277b64fc83fb40",
      "description": "desc",
      "descriptionEn": "desc",
      "disableFlag": false,
      "extAttrMap": {},
      "extAttrs": [],
      "fullPath": "496056851306123264/",
      "id": "496056851306123264",
      "lastUpdateTime": "2023-05-05T12:32:49.642+0000",
      "leafFlag": true,
      "modifier": "test1 3c03e719256a427eb9277b64fc83fb40",
      "name": "testFolderCn",
      "nameEn": "testFolder",
      "parentNode": null,
      "rawFullPath": "496056851306123264/",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Folder",
      "rdmVersion": 1,
      "rootNode": null,
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2023-02-10T16:13:35.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2023-02-10T16:13:35.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      },
      "type": "test"
    }
  ],
  "errors": [],
  "result": "SUCCESS"
}
```
### 成功响应示例（HTTP 202）

```json
"{\n    \"result\": \"SUCCESS\",\n    \"data\": [\n        {\n            \"id\": \"495999803990220800\",\n            \"creator\": \"XDM_Developer 93172bbfd0f64437956d4c9de9345386\",\n            \"modifier\": \"XDM_Developer 93172bbfd0f64437956d4c9de9345386\",\n            \"createTime\": \"2023-05-05T08:46:09.000+0000\",\n            \"lastUpdateTime\": \"2023-05-05T08:46:09.000+0000\",\n            \"rdmVersion\": 1,\n            \"rdmDeleteFlag\": 0,\n            \"rdmExtensionType\": \"XDMTeam\",\n            \"tenant\": {\n                \"id\": \"-1\",\n                \"creator\": \"xdmAdmin\",\n                \"modifier\": \"xdmAdmin\",\n                \"createTime\": \"2023-02-10T16:13:35.000+0000\",\n                \"lastUpdateTime\": \"2023-02-10T16:13:35.000+0000\",\n                \"rdmVersion\": 1,\n                \"rdmDeleteFlag\": 0,\n                \"rdmExtensionType\": \"Tenant\",\n                \"tenant\": null,\n                \"className\": \"Tenant\",\n                \"name\": \"basicTenant\",\n                \"description\": \"默认租户\",\n                \"kiaguid\": null,\n                \"securityLevel\": \"internal\",\n                \"code\": \"basicTenant\",\n                \"disableFlag\": false,\n                \"dataSource\": \"DefaultDataSource\"\n            },\n            \"className\": \"XDMTeam\",\n            \"descriptionEn\": \"TestTeamDel\",\n            \"name\": \"TestTeamDel\",\n            \"description\": \"TestTeamDel\",\n            \"nameEn\": \"TestTeamDel\",\n            \"disableFlag\": false\n        },\n\t\t...\n    ],\n    \"errors\": [],\n    \"pageInfo\": {\n        \"curPage\": 1,\n        \"pageSize\": 20,\n        \"totalRows\": 63,\n        \"totalPages\": 4\n    }\n}"
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IIT.01401000",
  "error_msg": "Bad Request",
  "result": null,
  "trance_id": null
}
```

## 常见错误码

该云服务暂无内置错误码数据。
