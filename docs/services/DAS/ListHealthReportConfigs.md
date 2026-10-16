# ListHealthReportConfigs

批量查询实例的健康报告模板配置，用于批量巡检实例组场景下查看组内实例的模板配置。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/health-report-configs/batch-query`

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
```

## 请求示例

1. 执行 `hcloud DAS ListHealthReportConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListHealthReportConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListHealthReportConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configs.[N].instance_id
    string    实例ID。
  configs.[N].template_id
    integer    关联的模板ID，未配置时为null。
  configs.[N].template_name
    string    关联的模板名称，未配置时为null。
  configs.[N].system
    boolean    关联的模板是否为系统预设模板，未配置时为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
      "system": false,
      "template_id": 1001,
      "template_name": "自定义精简模板"
    },
    {
      "instance_id": "ccfa975193f1402fa11a6d4fd6baf5fbin01",
      "system": null,
      "template_id": null,
      "template_name": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
