# UpdateHealthReportTemplate

更新健康报告模板，采用全量更新语义。系统预设模板不可更新。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/health-report-templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --template_id
    required    string    path    健康报告模板ID。
  --chapters_config.{*}.enabled
    required    boolean    body    是否启用该章节。BASIC_INFO章节始终为true。
  --template_name
    required    string    body    模板名称。
  --chapters_config.{*}.sub_chapters.{*}
    optional    boolean    body    子章节配置，key为子章节编码，value为是否启用。无子章节的章节可不传此字段。
  --description
    optional    string    body    模板描述。
```

## 请求示例

1. 执行 `hcloud DAS UpdateHealthReportTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS UpdateHealthReportTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "chapters_config": {
      "{*}": {
        "enabled": true,
        "sub_chapters": {
          "{*}": true
        }
      }
    },
    "description": "value",
    "template_name": "value"
  },
  "path": {
    "project_id": "value",
    "template_id": "value"
  }
}
```

```bash
hcloud DAS UpdateHealthReportTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
