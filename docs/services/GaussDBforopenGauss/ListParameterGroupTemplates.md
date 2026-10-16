# ListParameterGroupTemplates

获取参数模板列表，包括所有数据库的默认参数模板和用户创建的参数模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.2/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    指定接口返回信息的语言类型。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn：中文
    - en-us：英文
    
    **默认取值**:
    en-us
  --limit
    optional    integer    query    **参数解释**:
    查询记录数。例如该参数设定为10，则查询结果最多只显示10条记录。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1, 100]
    **默认取值**:
    默认为100。
  --offset
    optional    integer    query    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。例如：该参数指定为0，limit指定为10，则只展示第1~10条数据。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0, 2147483647]
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListParameterGroupTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**:
    参数模板总记录数。
    **取值范围**:
    [0, 2147483647]，取决于实际查询大小。
  configurations.[N].id
    string    **参数解释**:
    参数模板ID。参数模板的唯一标识。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
  configurations.[N].name
    string    **参数解释**:
    参数模板名称。
    **取值范围**:
    参数模板名称在1到64个字符之间，区分大小写，可包含字母、数字、英文中划线、下划线或句点，不能包含其他特殊字符。
  configurations.[N].description
    string    **参数解释**:
    参数模板描述。
    **取值范围**:
    描述不能超过256个字符，且不能包含回车和 ! < " = ' > &这些特殊字符。
  configurations.[N].datastore_version
    string    **参数解释**:
    引擎版本。
    **取值范围**:
    不涉及。
  configurations.[N].datastore_name
    string    **参数解释**:
    引擎名称。
    **取值范围**:
    GaussDB。
  configurations.[N].node_type
    string    **参数解释**:
    节点类型。
    **取值范围**:
    - independent：独立部署。
    - ha：集中式。
    - combined：混合部署。
  configurations.[N].ha_mode
    string    **参数解释**:
    实例类型。
    **取值范围**:
    - Enterprise：分布式实例（企业版）。
    - centralization_standard：集中式版实例。
    
    区分大小写。
  configurations.[N].created
    string    **参数解释**:
    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。例如：2024-07-03T14:18:55。
    **取值范围**:
    不涉及。
  configurations.[N].updated
    string    **参数解释**:
    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。例如：2024-07-03T14:18:55。
    **取值范围**:
    不涉及。
  configurations.[N].user_defined
    boolean    **参数解释**:
    是否是用户自定义参数模板。
    **取值范围**:
    - false：表示为系统默认参数模板。
    - true：表示为用户自定义参数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "GaussDB",
      "datastore_version": "V2.0-2.0",
      "description": "Default parameter template for Enterprise Edition GaussDB V2.0-2.0-Independent",
      "ha_mode": "enterprise",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr14",
      "name": "Default-Enterprise-Edition-GaussDB-V2.0-2.0-INDEP",
      "node_type": "independent",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
