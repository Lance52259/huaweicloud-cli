# ListApplicationDetails

租户通过该接口可以查询某个租户的详细信息，配合query_type字段查询应用的基本信息，系统配置信息，文档块信息，也可以查询全部信息。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`GET /v1/tenants/application/detail/{{application_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenant_id
    required    string    header    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-50]个字符。
    **默认取值**：
    不涉及。
  --application_id
    required    string    path    **参数解释**：
    应用ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-256]个字符。
    **默认取值**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    单页数量。
    **约束限制**：
    仅当query_type为3或者4时该字段有效。
    **取值范围**：
    [1-100]。
    **默认取值**：
    20。
  --offset
    optional    integer    query    **参数解释**：
    页码。
    **约束限制**：
    仅当query_type为3或者4时该字段有效。
    **取值范围**：
    不涉及。
    **默认取值**：
    1。
  --query_type
    optional    string    query    **参数解释**：
    查询类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 0：应用基本信息。
    - 1：系统配置信息。
    - 2：文档块信息。
    - 3：发布信息。
    - 4：所有信息
    **默认取值**：
    0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DocZip ListApplicationDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DocZip ListApplicationDetails --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "query_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DocZip ListApplicationDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basic_info.name
    string    **参数解释**：
    应用名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  basic_info.icon
    string    **参数解释**：
    应用图标URL，当前仅支持预置应用图标，取值为0~9的数字，分别标识第1到第10张预置图标。
    **约束限制**：
    0~9的数字。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  basic_info.description
    string    **参数解释**：
    应用描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  system_config.font_family
    string    **参数解释**：
    默认字体。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-32]个字符。
    **默认取值**：
    不涉及。
  system_config.font_size
    string    **参数解释**：
    字体大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-10]个字符。
    **默认取值**：
    不涉及。
  system_config.line_height
    string    **参数解释**：
    行间距。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-10]个字符。
    **默认取值**：
    不涉及。
  blocks_info
    object    **参数解释**：
    文档块信息，仅当query_type为2或者4时返回。
    支持more和basic两个列表，分别标识基础文档块和扩展文档块。
    - basic：基础文档块列表，元素为文档块对象。
    - more：扩展文档块列表，元素为文档块对象或分组标题对象。
    - release_state：发布状态，true为已发布，false为未发布。
    文档块对象支持字段如下：
    - code：文档块编码。
    - pinyin：文档块简称。
    - quanpin：文档块全程。
    - name：文档块名称。
    - icon：文档块图标。
    - show：是否展示： true为展示，false为不展示。
    - source：文档块来源，0标识系统文档块，分组标题对象中1标识自定义分组。
    - darkIcon：暗黑模式文档块图标。
    - key：文档块key值。
    - data：文档块附加数据，可为字符串或对象（可选）。
    分组标题对象字段如下：
    - source：分组来源。
    - title：分组标题。
    **取值范围**：
    不涉及。
  release_info.[N].id
    string    **参数解释**：
    应用ID。
    **取值范围**：
    [1-256]个字符。
  release_info.[N].name
    string    **参数解释**：
    应用名称。
    **取值范围**：
    [1-200]个字符。
  release_info.[N].release_state
    string    **参数解释**：
    应用状态。
    **取值范围**：
    - 0：待发布。
    - 1：已发布，生效状态。
    - 2：已发布，失效状态。
  release_info.[N].release_note
    string    **参数解释**：
    发布说明。
    **取值范围**：
    [1-500]字符。
  release_info.[N].create_user_id
    string    **参数解释**：
    创建用户ID。
    **取值范围**：
    [1-50]个字符。
  release_info.[N].created_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  release_info.[N].update_user_id
    string    **参数解释**：
    创建用户ID。
    **取值范围**：
    [1-50]个字符。
  release_info.[N].updated_at
    string    **参数解释**：
    [更新时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [更新时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  release_info.[N].version
    string    **参数解释**：
    版本号。
    **取值范围**：
    [1-50]个字符。
  idp_info.idp_type
    string    **参数解释**：
    身份提供方类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - oidc：OIDC签名。
    - self_signed_jwt：自签。
    **默认取值**：
    不涉及。
  idp_info.idp_issuer
    string    **参数解释**：
    身份提供方的 Issuer URL。
    **约束限制**：
    格式如：https://idp.example.com。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  idp_info.idp_signing_alg
    string    **参数解释**：
    签名算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    - RS256：RS256算法。
    - ES256：ES256算法。
    **默认取值**：
    不涉及。
  idp_info.idp_audience
    string    **参数解释**：
    预期的 Audience。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  idp_info.public_keys.[N].kid
    string    **参数解释**：
    Key ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-128]个字符。
    **默认取值**：
    不涉及。
  idp_info.public_keys.[N].public_key
    string    **参数解释**：
    PEM 格式公钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-2048]的字符串。
    **默认取值**：
    不涉及。
  idp_info.public_keys.[N].created_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  idp_info.public_keys.[N].updated_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  idp_info.created_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  idp_info.updated_at
    string    **参数解释**：
    [创建时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:his)
    [创建时间。UTC时间。格式为YYYY-MM-DD HH:mm:ss。例如：2023-11-24 17:35:25。](tag:hws)
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    发布信息的总数量，仅当查询包含发布信息时，该字段返回。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic_info": {
    "description": "成都博物馆APP",
    "icon": "1",
    "name": "成都博物馆"
  },
  "idp_info": null,
  "release_info": [],
  "system_config": {
    "font_family": "Microsoft YaHei",
    "font_size": 12,
    "line_height": 1
  },
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
