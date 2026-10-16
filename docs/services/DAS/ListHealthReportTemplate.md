# ListHealthReportTemplate

查询租户可用的健康报告模板列表，包含系统预设模板和自定义模板。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/health-report-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
```

## 请求示例

```bash
hcloud DAS ListHealthReportTemplate --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].template_id
    integer    模板ID。
  templates.[N].template_name
    string    模板名称。
  templates.[N].description
    string    模板描述。
  templates.[N].system
    boolean    是否为系统预设模板（true-系统模板 false-自定义模板）。
  templates.[N].chapters_config.{*}.enabled
    boolean    是否启用该章节。
  templates.[N].chapters_config.{*}.sub_chapters.{*}
    boolean    子章节配置，key为子章节编码，value为是否启用。
  templates.[N].create_at
    integer    创建时间（Unix timestamp），单位：毫秒。
  templates.[N].update_at
    integer    更新时间（Unix timestamp），单位：毫秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "chapters_config": {
        "BASIC_INFO": {
          "enabled": true
        },
        "FULL_SQL": {
          "enabled": true
        },
        "INSPECTION_SCORE": {
          "enabled": true
        },
        "PERFORMANCE_TREND": {
          "enabled": true
        },
        "SLOW_SQL": {
          "enabled": true
        },
        "SPACE_ANALYSIS": {
          "enabled": true
        },
        "TRANSACTION_ANALYSIS": {
          "enabled": true
        }
      },
      "create_at": 1720000000000,
      "description": "包含所有诊断内容",
      "system": true,
      "template_id": 1,
      "template_name": "完整版",
      "update_at": 1720000000000
    },
    {
      "chapters_config": {
        "BASIC_INFO": {
          "enabled": true
        },
        "SLOW_SQL": {
          "enabled": true
        }
      },
      "create_at": 1725000000000,
      "description": "只关注慢SQL和性能趋势",
      "system": false,
      "template_id": 1001,
      "template_name": "自定义精简模板",
      "update_at": 1725000000000
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
