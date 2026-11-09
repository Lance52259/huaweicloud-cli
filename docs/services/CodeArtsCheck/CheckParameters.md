# CheckParameters

查询任务规则集的检查参数

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/ruleset/{{ruleset_id}}/check-parameters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ruleset_id
    required    string    path    规则集ID
  --task_id
    required    string    path    任务ID
  --language
    required    string    query    规则集语言
```

## 请求示例

```bash
hcloud CodeArtsCheck CheckParameters --cli-profile=profileName --project_id=value --ruleset_id=value --task_id=value --language=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  check_id
    integer    **参数解释：**
    检查工具ID。
    **取值范围:**
    ≥0
  checker_configs
    array    **参数解释：**
    检查参数配置信息。
  checker_configs.cfg_key
    string    **参数解释：**
    检查参数对应的Key值。
    **取值范围:**
    不涉及。
  checker_configs.default_value
    string    **参数解释：**
    检查参数默认值。
    **取值范围:**
    不涉及。
  checker_configs.description
    string    **参数解释：**
    检查参数说明。
    **取值范围:**
    不涉及。
  checker_configs.is_required
    integer    **参数解释：**
    是否必填参数。
    **取值范围:**
    - 0：非必填。
    - 1：必填。
  checker_configs.name
    string    **参数解释：**
    检查参数名称。
    **取值范围:**
    不涉及。
  checker_configs.option_value
    string    **参数解释：**
    检查参数可选项。
    **取值范围:**
    不涉及。
  checker_configs.status
    string    **参数解释：**
    参数状态。
    **取值范围:**
    - on：启用。
    - off：未启用。
  checker_configs.type
    integer    **参数解释：**
    参数类型。
    **取值范围:**
    - 0：文本。
    - 2：有可选项。
  checker_configs.value
    string    **参数解释：**
    检查参数值。
    **取值范围:**
    不涉及。
  name
    string    **参数解释：**
    编译参数名称。
    **取值范围:**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "check_id": 11,
    "checker_configs": [
      {
        "cfg_key": "javaCompileTool",
        "default_value": "maven",
        "description": "java编译工具",
        "is_required": 0,
        "name": "java编译工具",
        "option_value": "maven,gradle",
        "status": "off",
        "type": 2,
        "value": "maven"
      }
    ],
    "name": "Java"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
