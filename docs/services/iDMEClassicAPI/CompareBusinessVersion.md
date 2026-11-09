# CompareBusinessVersion

本接口用于根据主对象ID（id），获取指定Master-Branch-Version（M-V）模型下两个不同版本实例的完整数据快照，以便进行属性与关系的差异对比。
**建议：**
本接口为基础对比功能。为获得更优的对比体验和更细粒度的控制（如仅对比属性或仅对比关系），推荐使用数据建模引擎（xDM Foundation，简称xDM-F）新增的差异对比接口，即instance-attrs-comparison（属性对比）和instance-relation-comparison（关系对比）接口。更多内容可在应用运行态的“数据服务管理 > 全量数据服务 > 系统管理API > 属性对比API”中查看。

在调用本接口前，请确保目标数据模型满足以下条件：
1. 已在应用设计态完成M-V模型实体（即“父模型”为“VersionObject”的数据实体）的创建与发布。具体操作请参见[创建数据实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0007.html)、[创建关系实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0022.html)和[应用发布](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0085.html)。
2. 已将对应应用成功部署至运行态。具体操作请参见[部署应用](https://support.huaweicloud.com/consog-idme/idme_consog_0022.html)。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/compareBusinessVersion`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --identifier
    required    string    path    **参数解释：**
    
    应用的唯一标识。
    
    - 于2023年06月01日之前创建的应用，其唯一标识为该应用的名称。
    - 于2023年06月01日之后创建的应用，其唯一标识为该应用的ID。
    获取方法请参见[获取运行服务清单 - ListEnvs](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
  --modelName
    required    string    path    **参数解释：**
    
    M-V模型的英文名称。
    
    **约束限制：**
    
    必须为已发布的M-V模型，单实体、关系实体不支持。
    
    **取值范围：**
    
    以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --params.basicVersion
    required    string    body    **参数解释：**
    
    基础版本号，作为对比的基准版本。格式为“大版本.迭代版本”，如“A.1”。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.correlationVersion
    required    string    body    **参数解释：**
    
    对比版本号，与基础版本进行对比的目标版本。格式为“大版本.迭代版本”，如“B.2”。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.id
    required    string    body    **参数解释：**
    
    主对象ID，用于定位待对比版本所属的主对象。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    -9223372036854775808到9223372036854775807的整数。
    
    **默认取值：**
    
    不涉及。
  --applicationId
    optional    string    body    **参数解释：**
    
    应用ID，用于指定实例所属的应用。
    当URL路径中已能明确应用上下文时，此参数可不传。
    获取方法请参见[获取租户下的应用清单 - ListApps](https://support.huaweicloud.com/api-idme/ListApps.html)。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    由英文字母和数字组成，且长度固定为32个字符。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI CompareBusinessVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI CompareBusinessVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "basicVersion": "A.1",
      "correlationVersion": "B.2",
      "id": "602443425911939073"
    }
  },
  "path": {
    "identifier": "value",
    "modelName": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud iDMEClassicAPI CompareBusinessVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    **参数解释：**
    
    请求结果。
    
    **取值范围：**
    
    - SUCCESS：请求成功。
    - FAIL：请求失败。
  data.[N]
    array<object>    **参数解释：**
    
    请求数据。
    
    **取值范围：**
    
    不涉及。
  errors.[N]
    array<string>    **参数解释：**
    
    异常信息，当请求失败时返回具体的错误描述。
    
    **取值范围：**
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"id\": \"602443425911939072\",\n      \"creator\": \"test1\",\n      \"modifier\": \"test1\",\n      \"createTime\": 2024-02-19T06:38:10.406+0000,\n      \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"VersionModel\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"modifier\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"nameEn\": null,\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"VersionModel\",\n      \"name\": \"这是A版本\",\n      \"description\": \"这是A版本\",\n      \"kiaguid\": \"18409de0386546f8af4bb6c1dc5cf50f\",\n      \"securityLevel\": \"internal\",\n      \"master\": {\n        \"id\": \"602443425911939073\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.419+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 4,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"VersionModelMaster\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"VersionModelMaster\"\n      },\n      \"branch\": {\n        \"id\": \"602443425911939074\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-02-19T06:38:10.464+0000,\n        \"lastUpdateTime\": 2024-02-19T06:56:43.319+0000,\n        \"rdmVersion\": 4,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"VersionModelBranch\",\n        \"tenant\": {\n          \"id\": \"-1\",\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"VersionModelBranch\",\n        \"version\": \"A\"\n      },\n      \"latest\": false,\n      \"latestIteration\": true,\n      \"versionCode\": 1,\n      \"iteration\": 1,\n      \"version\": \"A\",\n      \"latestVersion\": true,\n      \"workingCopy\": false,\n      \"workingState\": {\n        \"code\": \"CHECKED_IN\",\n        \"cnName\": \"已检入\",\n        \"enName\": \"checked in\",\n        \"alias\": \"CHECKED_IN\"\n      },\n      \"checkOutUserName\": null,\n      \"checkOutTime\": null,\n      \"preVersionId\": null,\n      \"relations\": []\n    },\n    {\n      \"rdmVersion\": 2,\n      \"description\": \"这是B版本\",\n      \"version\": \"B\",\n      \"branch\": {\n        \"id\": \"602443476277137408\",\n        \"clazz\": \"VersionModelBranch\"\n      },\n      \"preVersionId\": \"602443476272943104\",\n      \"versionCode\": 2,\n      \"hibernateVersion\": 3,\n      \"latestVersion\": true,\n      \"createTime\": 2024-02-23T06:38:10.406+0000,\n      \"name\": \"这是B版本\",\n      \"iteration\": 2,\n      \"id\": \"602443507797336064\",\n      \"relations\": [],\n      \"latest\": true,\n      \"lastUpdateTime\": 2024-02-23T06:38:10.406+0000\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
