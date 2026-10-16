# ListOpsDatasetSchemas

该接口用于专门检索指定评测集信息，获取所有字段的名称、数据类型及约束规则，为数据处理提供标准的Schema视图。
适用场景：
- 数据导入校验：在用户上传或导入数据前，核对本地文件格式是否与评测集定义的字段规范一致。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}/schemas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
```

## 请求示例

```bash
hcloud AgentArts ListOpsDatasetSchemas --cli-profile=profileName --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    **参数解释：**
    字段的唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  [N].name
    string    **参数解释：**
    字段的键名（Key），用于在数据条目中作为属性名。
    **取值范围：**
    建议符合变量命名规范的字符串。
  [N].type
    string    **参数解释：**
    字段的数据类型，定义数据的存储和解析方式。
    **取值范围：**
    支持String, Integer, Float, Boolean, Object, Array<String>,Array<Integer>,Array<Float>,Array<Boolean>,Array<Object> 以及Trajectory。
  [N].description
    string    **参数解释：**
    对该字段业务含义或用途的详细文字说明。
    **取值范围：**
    描述字段的业务含义或用途的文本，最大长度10000字符。
  [N].is_required
    boolean    **参数解释：**
    标识该字段在数据条目中是否为必须存在的必填项。
    **取值范围：**
    - true：必填
    - false：选填
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "description": "用户提问内容",
    "id": "550e8400-e29b-41d4-a716-446655440011",
    "is_required": true,
    "name": "question",
    "type": "String"
  },
  {
    "description": "预期的标准参考答案",
    "id": "550e8400-e29b-41d4-a716-446655440012",
    "is_required": false,
    "name": "expected_answer",
    "type": "String"
  },
  {
    "description": "外部检索上下文或背景知识",
    "id": "550e8400-e29b-41d4-a716-446655440013",
    "is_required": false,
    "name": "context",
    "type": "Object"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
