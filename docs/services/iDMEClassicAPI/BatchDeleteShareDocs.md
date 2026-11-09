# BatchDeleteShareDocs

本接口用于批量删除结构化文档的分享权限记录，撤销已共享文档的访问权限。当项目结束、人员岗位变动或文档权限需要回收时，可调用本接口一次性撤销多个用户的文档分享权限。
- 调用本接口时，需在ids中传入待删除的分享权限记录ID列表，系统将对列表中的分享记录执行批量删除。
- 分享权限删除后，被分享用户将无法再通过原分享渠道访问该文档。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`DELETE /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/structured-doc/share-doc/batch`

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
  --params.ids.[N]
    required    array<string>    body    **参数解释：**
    
    待删除分享权限记录的ID集合。可以通过接口“查询结构化文档分享授权列表”的StructuredDocShareViewDTO.id进行获取。
    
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

执行 `hcloud iDMEClassicAPI BatchDeleteShareDocs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI BatchDeleteShareDocs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": {
      "ids": [
        {}
      ]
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
hcloud iDMEClassicAPI BatchDeleteShareDocs --cli-profile=profileName --cli-jsonInput=request.json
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
    array<integer>    **参数解释：**
    
    请求数据，返回本次操作影响的记录数。
    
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
{
  "data": [],
  "errors": [],
  "result": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
