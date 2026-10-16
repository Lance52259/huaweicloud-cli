# BatchSetHealthReportConfig

批量设置实例的健康报告模板配置，用于批量巡检实例组场景。此为实例级配置，修改后将同时影响实例的日报订阅报告内容。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/health-report-configs/batch-set`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。 zh-cn：中文。
  --instance_ids.[N]
    required    array<string>    body    实例ID列表，最大100条。
  --template_id
    required    string    body    健康报告模板ID。
```

## 请求示例

1. 执行 `hcloud DAS BatchSetHealthReportConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS BatchSetHealthReportConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "template_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS BatchSetHealthReportConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].instance_id
    string    实例ID。
  results.[N].success
    boolean    是否设置成功（true-成功 false-失败）。
  results.[N].error_msg
    string    失败时的错误信息，成功时为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "error_msg": null,
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "success": true
    },
    {
      "error_msg": "实例不存在或无权限",
      "instance_id": "ccfa975193f1402fa11a6d4fd6baf5fbin01",
      "success": false
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
