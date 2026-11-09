# ShowBlocks

租户可通过该接口获取当前租户下支持的所有文档块信息，在“创建应用”接口中，可根据业务需求为不同的应用选择不同的文档块数据。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`GET /v1/tenants/application/block`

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
```

## 请求示例

```bash
hcloud DocZip ShowBlocks --cli-profile=profileName --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blocks_info
    object    **参数解释**：
    文档块信息。支持more和basic两个列表，分别标识基础文档块和扩展文档块。
    - basic：基础文档块列表，元素为文档块对象。
    - more：扩展文档块列表，元素为文档块对象或分组标题对象。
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
    [1-65535]字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic": [
    {
      "code": "MenuItem.Image",
      "darkIcon": "tupian.svg",
      "icon": "tupian.svg",
      "key": "hw_40",
      "name": "keyboardTuPian",
      "pinyin": "tp",
      "quanpin": "tupian",
      "show": true,
      "source": 0
    }
  ],
  "more": [
    {
      "code": "MenuItem.Heading1",
      "darkIcon": "biaoti1.svg",
      "icon": "biaoti1.svg",
      "key": "hw_12",
      "name": "blockbiaoTiYi",
      "pinyin": "h1",
      "quanpin": "biaoti1",
      "show": true,
      "source": 0
    }
  ]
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
