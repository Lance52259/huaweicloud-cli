# GetAvaliableZone

该API用于查询可用区列表

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v2/availabilityZones`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --locale
    optional    string    query    **参数解释**：
    该参数用于按所在区域显示可用区名称
    **取值范围**：
    - zh-cn: 显示中文名称，例如：“可用区1”
    - en-us: 显示英文名称，例如：“AZ1”
```

## 请求示例

```bash
hcloud CCE GetAvaliableZone/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释**：
    可用区ID
    **取值范围**：
    不涉及
  [N].name
    string    **参数解释**：
    可用区名称
    **取值范围**：
    不涉及
  [N].displayName
    string    **参数解释**：
    可用区按所在区域显示的名称
    **取值范围**：
    不涉及
  [N].azGroupIds.[N]
    array<string>    **参数解释**：
    可用区所属的可用区组，一个可用区可能属于多个可用区组
    **取值范围**：
    不涉及
  [N].publicBorderGroup
    string    **参数解释**：
    EIP所属的组，IES边缘场景为可用区ID，中心区统一为“center”
    **取值范围**：
    不涉及
  [N].category
    string    **参数解释**：
    可用区分类
    **取值范围**：
    - Default: 中心云可用区
    - IES: 专属云可用区
    - HomeZone: 智能边缘云可用区
  [N].alias
    string    **参数解释**：
    可用区名称别名
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "alias": "可用区a",
    "azGroupIds": [
      "cn-north-4-all"
    ],
    "category": "Default",
    "displayName": "可用区a",
    "id": "cn-north-4a",
    "name": "可用区a",
    "publicBorderGroup": "center"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
