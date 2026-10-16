# ShowMetricThreshold

获取指标阈值

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/tenant-panel/get-metric-threshold`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型
  --metric_names.[N]
    required    array<string>    body    指标名称
```

## 请求示例

1. 执行 `hcloud DAS ShowMetricThreshold --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowMetricThreshold --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "metric_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowMetricThreshold --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engine_type
    string    数据库类型
  items.[N].metric_code
    string    指标码
  items.[N].metric_name
    string    指标名
  items.[N].threshold
    number    阈值
  items.[N].unit
    string    单位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "engine_type": "string",
  "items": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
