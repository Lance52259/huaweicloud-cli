# BatchCreateShareDocs

本接口用于批量创建结构化文档的分享记录，实现文档的跨用户或跨团队协作共享。当需要将产品设计说明书、工艺卡片、BOM清单等结构化文档共享给团队成员、上下游合作伙伴或全体用户时，可调用本接口一次性完成批量分享配置。
- 调用本接口时，需在params数组中传入多个分享记录，每个元素对应一条文档分享配置。
- 分享时可指定被分享用户的权限级别：
  - 当auth_type为read时，被分享用户仅可查看文档内容。
  - 当auth_type为write时，被分享用户可查看和编辑文档内容。
- 当shared_user_id和shared_user_name均设置为all时，表示将文档分享给所有用户。

- 云服务：iDMEClassicAPI（iDMEClassicAPI）
- 接口版本：v1
- 请求方式：`POST /rdm_{{identifier}}_app/publicservices/api/{{modelName}}/structured-doc/share-doc/batch`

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
  --params.[N].auth_type
    optional    string    body    **参数解释：**
    
    认证类型，用于指定被分享用户对文档的访问权限级别。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - read：只读权限，被分享用户仅可查看文档内容，适用于文档发布、信息同步等场景。
    - write：读写权限，被分享用户可查看和编辑文档内容，适用于协同设计、工艺评审等场景。
    
    **默认取值：**
    
    不涉及。
  --params.[N].modifier
    optional    string    body    **参数解释：**
    
    更新者账号，用于记录执行本次分享操作的用户信息。
    若不指定，默认使用当前调用者账号。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    当前调用者账号。
  --params.[N].share_user_id
    optional    string    body    **参数解释：**
    
    分享用户ID，用于标识执行本次分享操作的用户。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].share_user_name
    optional    string    body    **参数解释：**
    
    分享用户名，用于标识执行本次分享操作的用户名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
  --params.[N].shared_user_id
    optional    string    body    **参数解释：**
    
    被分享用户ID，用于指定接收文档分享的目标用户。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - all：表示分享给所有用户。
    - 其他值：指定具体用户的ID。
    
    **默认取值：**
    
    不涉及。
  --params.[N].shared_user_name
    optional    string    body    **参数解释：**
    
    被分享用户名，用于指定接收文档分享的目标用户名称。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    - all：表示分享给所有用户。
    - 其他值：指定具体用户的名称。
    
    **默认取值：**
    
    不涉及。
  --params.[N].structured_doc_id
    optional    string    body    **参数解释：**
    
    结构化文档ID，系统生成的文档主键唯一标识，用于指定待分享的目标文档。
    
    **约束限制：**
    
    不涉及。
    
    **取值范围：**
    
    不涉及。
    
    **默认取值：**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud iDMEClassicAPI BatchCreateShareDocs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud iDMEClassicAPI BatchCreateShareDocs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "applicationId": "04219627d6794f37ae26e8aba250415d",
    "params": [
      {
        "auth_type": "string",
        "modifier": "string",
        "share_user_id": "string",
        "share_user_name": "string",
        "shared_user_id": "string",
        "shared_user_name": "string",
        "structured_doc_id": "string"
      }
    ]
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
hcloud iDMEClassicAPI BatchCreateShareDocs --cli-profile=profileName --cli-jsonInput=request.json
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
