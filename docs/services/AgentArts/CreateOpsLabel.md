# CreateOpsLabel

该接口用于创建新标签，支持文本标签和布尔类型的自定义标签，适用于资源分类、数据标注和标签管理的场景。
适用场景：
- 在评估任务管理中，创建新的标签以便对任务进行分类标记（如按业务线、优先级分类）。
- 根据业务发展需要，扩展现有的标签系统，增加新的数据分类维度，支持更细粒度的数据管理。
- 建立标准化的标签体系，将分散的资源通过标签进行关联和统一管理，提升使用效率。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/labels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --enums.[N].tag_value_name
    required    string    body    **参数解释：**
    标签面向用户展示的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    待创建的标签名称。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    长度为0-100。
    **默认取值：**
    不涉及。
  --type
    required    string    body    **参数解释：**
    标签的类型（如 free-text 等），用于定义标签的交互或存储逻辑。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    长度为0-100。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    对该标签用途或含义的详细描述。
    **约束限制：**
    字符串长度为0到400个字符。
    **取值范围：**
    长度为0-400。
    **默认取值：**
    不涉及。
  --enums.[N].color
    optional    string    body    **参数解释：**
    标签项展示颜色。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~1000。
    **默认取值：**
    不涉及。
  --enums.[N].id
    optional    string    body    **参数解释：**
    标签值的唯一标识符（ID）。
    **约束限制：**
    字符串长度0-100。
    **取值范围：**
    字符长度0-100。
    **默认值：**
    不涉及
  --enums.[N].order
    optional    integer    body    **参数解释：**
    标签项排序序号，数值越小展示越靠前（按升序排列）。
    **约束限制：**
    可选，非负整数。
    **取值范围：**
    0~10000。
    **默认取值：**
    0（不传时默认为0，按添加顺序展示）。
  --enums.[N].status
    optional    string    body    **参数解释：**
    标签项状态。
    **约束限制：**
    可选，必须为枚举值之一。
    **取值范围：**
    - ACTIVE：启用
    - INACTIVE：停用
    **默认取值：**
    ACTIVE（不传默认为启用）。
```

## 请求示例

1. 执行 `hcloud AgentArts CreateOpsLabel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsLabel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enums": [
      {
        "color": "value",
        "id": "value",
        "order": 1,
        "status": "value",
        "tag_value_name": "value"
      }
    ],
    "name": "value",
    "type": "value"
  }
}
```

```bash
hcloud AgentArts CreateOpsLabel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    创建成功的标签唯一标识符（ID）。
    **约束限制：**
    不涉及。
    **取值范围：**
    只能由英文字母、数字及连字符(-)组成，长度为0~64个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "label_id": "1769499746650415700514"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "Key: 'CreateTagRequest.Type' Error:Field validation for 'Type' failed on the 'oneof' tag"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
