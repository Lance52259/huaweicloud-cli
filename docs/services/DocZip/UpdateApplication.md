# UpdateApplication

租户可通过该接口修改某个应用的名称，系统设置等信息。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`PUT /v1/tenants/application/{{application_id}}`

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
  --basic_info.description
    optional    string    body    **参数解释**：
    应用描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  --basic_info.icon_url
    optional    string    body    **参数解释**：
    应用图标URL，当前仅支持预置应用图标，取值为0~9的数字，分别标识第1到第10张预置图标。
    **约束限制**：
    0~9的数字。
    **取值范围**：
    [1-200]的字符串。
    **默认取值**：
    不涉及。
  --basic_info.name
    optional    string    body    **参数解释**：
    应用名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-200]个字符。
    **默认取值**：
    不涉及。
  --blocks_config
    optional    object    body    **参数解释**：
    文档块配置。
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
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.idp_audience
    optional    string    body    **参数解释**：
    预期的 Audience。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.idp_issuer
    optional    string    body    **参数解释**：
    身份提供方的 Issuer URL。
    **约束限制**：
    格式如：https://idp.example.com。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.idp_signing_alg
    optional    string    body    **参数解释**：
    签名算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    - RS256：RS256算法。
    - ES256：ES256算法。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.idp_type
    optional    string    body    **参数解释**：
    身份提供方类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - oidc：OIDC签名。
    - self_signed_jwt：自签。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.public_keys.kid
    optional    string    body    **参数解释**：
    Key ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-128]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.public_keys.op_type
    optional    string    body    **参数解释**：
    操作类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - add：新增。
    - update：更新。
    - delete：删除
    **默认取值**：
    不涉及。
  --idp_detail.add_idp.public_keys.public_key
    optional    string    body    **参数解释**：
    PEM 格式公钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-2048]的字符串。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.idp_audience
    optional    string    body    **参数解释**：
    预期的 Audience。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.idp_issuer
    optional    string    body    **参数解释**：
    身份提供方的 Issuer URL。
    **约束限制**：
    格式如：https://idp.example.com。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.idp_signing_alg
    optional    string    body    **参数解释**：
    签名算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    - RS256：RS256算法。
    - ES256：ES256算法。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.idp_type
    optional    string    body    **参数解释**：
    身份提供方类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - oidc：OIDC签名。
    - self_signed_jwt：自签。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.public_keys.kid
    optional    string    body    **参数解释**：
    Key ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-128]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.public_keys.op_type
    optional    string    body    **参数解释**：
    操作类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - add：新增。
    - update：更新。
    - delete：删除
    **默认取值**：
    不涉及。
  --idp_detail.del_idp.public_keys.public_key
    optional    string    body    **参数解释**：
    PEM 格式公钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-2048]的字符串。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.idp_audience
    optional    string    body    **参数解释**：
    预期的 Audience。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.idp_issuer
    optional    string    body    **参数解释**：
    身份提供方的 Issuer URL。
    **约束限制**：
    格式如：https://idp.example.com。
    **取值范围**：
    [1-512]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.idp_signing_alg
    optional    string    body    **参数解释**：
    签名算法。
    **约束限制**：
    不涉及。
    **取值范围**：
    - RS256：RS256算法。
    - ES256：ES256算法。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.idp_type
    optional    string    body    **参数解释**：
    身份提供方类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - oidc：OIDC签名。
    - self_signed_jwt：自签。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.public_keys.kid
    optional    string    body    **参数解释**：
    Key ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-128]个字符。
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.public_keys.op_type
    optional    string    body    **参数解释**：
    操作类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - add：新增。
    - update：更新。
    - delete：删除
    **默认取值**：
    不涉及。
  --idp_detail.update_idp.public_keys.public_key
    optional    string    body    **参数解释**：
    PEM 格式公钥。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-2048]的字符串。
    **默认取值**：
    不涉及。
  --system_config.font_family
    optional    string    body    **参数解释**：
    默认字体。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-32]个字符。
    **默认取值**：
    不涉及。
  --system_config.font_size
    optional    string    body    **参数解释**：
    字体大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-10]个字符。
    **默认取值**：
    不涉及。
  --system_config.line_height
    optional    string    body    **参数解释**：
    行间距。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-10]个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DocZip UpdateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DocZip UpdateApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "basic_info": {
      "description": "string",
      "icon_url": "string",
      "name": "string"
    },
    "blocks_config": {},
    "idp_detail": {
      "add_idp": {
        "idp_audience": "string",
        "idp_issuer": "string",
        "idp_signing_alg": "string",
        "idp_type": "string",
        "public_keys": {
          "kid": "string",
          "op_type": "string",
          "public_key": "string"
        }
      },
      "del_idp": {
        "idp_audience": "string",
        "idp_issuer": "string",
        "idp_signing_alg": "string",
        "idp_type": "string",
        "public_keys": {
          "kid": "string",
          "op_type": "string",
          "public_key": "string"
        }
      },
      "update_idp": {
        "idp_audience": "string",
        "idp_issuer": "string",
        "idp_signing_alg": "string",
        "idp_type": "string",
        "public_keys": {
          "kid": "string",
          "op_type": "string",
          "public_key": "string"
        }
      }
    },
    "system_config": {
      "font_family": "string",
      "font_size": "string",
      "line_height": "string"
    }
  },
  "path": {
    "application_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DocZip UpdateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
