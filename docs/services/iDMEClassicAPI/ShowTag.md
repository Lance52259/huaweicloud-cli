# ShowTag

本接口用于查询指定模型的数据实例已绑定的所有标签详情，返回标签的完整定义信息及所属标签组信息。
在调用本接口前，请确保目标数据模型满足以下条件：
1. 已在应用设计态创建并发布一个具有“标签管理”功能的数据模型。具体操作请参见[创建数据实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0007.html)、[创建关系实体](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0022.html)和[应用发布](https://support.huaweicloud.com/usermanual-idme/idme_usermanual_0085.html)。
2. 已将对应应用成功部署至运行态。具体操作请参见[部署应用](https://support.huaweicloud.com/consog-idme/idme_consog_0022.html)。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/queryTag`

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
    
    数据模型的英文名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    以大写字母开头，只能包含字母、数字、“_”，且长度为1-60个字符。
    
    **默认取值：**
    
    不涉及。
  --params.id
    required    string    body    **参数解释：**
    
    数据实例ID，用于指定待查询的数据实例。
    获取方法请参见[分页查询实例 - ShowFindUsingPost](https://support.huaweicloud.com/api-idme/ShowFindUsingPost.html)。
    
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
    
    - 于2023年06月01日之前创建的应用：由英文字母和数字组成，长度为1-36个字符。
    - 于2023年06月01日之后创建的应用：由英文字母和数字组成，且长度为32个字符。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI ShowTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI ShowTag --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "id": "616949021809840128"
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
hcloud iDMEClassicAPI ShowTag --cli-profile=profileName --cli-jsonInput=request.json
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
    
    请求数据，返回数据实例绑定的标签详情列表。若实例未绑定标签，则返回空数组。
    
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
"{\n  \"result\": \"SUCCESS\",\n  \"data\": [\n    {\n      \"id\": \"609779121987260416\",\n      \"creator\": \"test1\",\n      \"createTime\": 2023-12-04T11:52:48.000+0000,\n      \"modifier\": \"test1\",\n      \"lastUpdateTime\": 2023-12-04T12:07:59.000+0000,\n      \"rdmVersion\": 1,\n      \"rdmDeleteFlag\": 0,\n      \"rdmExtensionType\": \"Tag\",\n      \"tenant\": {\n        \"id\": \"-1\",\n        \"creator\": \"xdmAdmin\",\n        \"createTime\": 2023-12-01T01:25:21.000+0000,\n        \"modifier\": \"xdmAdmin\",\n        \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n        \"rdmVersion\": 1,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"Tenant\",\n        \"tenant\": null,\n        \"className\": \"Tenant\",\n        \"name\": \"basicTenant\",\n        \"description\": \"默认租户\",\n        \"code\": \"basicTenant\",\n        \"disableFlag\": false,\n        \"dataSource\": \"DefaultDataSource\"\n      },\n      \"className\": \"Tag\",\n      \"name\": null,\n      \"description\": \"测试标签\",\n      \"kiaguid\": null,\n      \"securityLevel\": \"internal\",\n      \"nameCn\": \"测试标签\",\n      \"nameEn\": \"Tag1\",\n      \"type\": null,\n      \"group\": {\n        \"id\": \"609778926910181376\",\n        \"creator\": \"test1\",\n        \"modifier\": \"test1\",\n        \"createTime\": 2024-03-14T08:03:45.000+0000,\n        \"lastUpdateTime\": 2024-03-14T08:04:17.000+0000,\n        \"rdmVersion\": 2,\n        \"rdmDeleteFlag\": 0,\n        \"rdmExtensionType\": \"TagGroup\",\n        \"tenant\": {\n          \"id\": -1,\n          \"creator\": \"xdmAdmin\",\n          \"modifier\": \"xdmAdmin\",\n          \"createTime\": 2023-12-01T01:25:21.000+0000,\n          \"lastUpdateTime\": 2023-12-01T01:25:21.000+0000,\n          \"rdmVersion\": 1,\n          \"rdmDeleteFlag\": 0,\n          \"rdmExtensionType\": \"Tenant\",\n          \"tenant\": null,\n          \"className\": \"Tenant\",\n          \"name\": \"basicTenant\",\n          \"description\": \"默认租户\",\n          \"kiaguid\": null,\n          \"securityLevel\": \"internal\",\n          \"nameEn\": null,\n          \"code\": \"basicTenant\",\n          \"disableFlag\": false,\n          \"dataSource\": \"DefaultDataSource\"\n        },\n        \"className\": \"TagGroup\",\n        \"name\": null,\n        \"description\": \"这是一个标签\",\n        \"kiaguid\": null,\n        \"securityLevel\": \"internal\",\n        \"color\": {\n          \"code\": \"GRAY\",\n          \"cnName\": \"灰色\",\n          \"enName\": \"GRAY\",\n          \"alias\": \"GRAY\"\n        },\n        \"nameCn\": \"这是一个标签组\",\n        \"nameEn\": \"TagGroup1\",\n        \"rootNode\": null,\n        \"parentNode\": null,\n        \"leafFlag\": true,\n        \"fullPath\": \"609778926910181376\",\n        \"rawFullPath\": \"609778926910181376\"\n      }\n    }\n  ],\n  \"errors\": []\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
