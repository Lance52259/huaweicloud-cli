# ShowInstanceMetric

查询实例指标

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/query-instance-metric`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型
  --infos.[N].instance_id
    required    string    body    实例ID
  --metric_names.[N]
    required    array<string>    body    指标名称
```

## 请求示例

1. 执行 `hcloud DAS ShowInstanceMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowInstanceMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_type": "value",
    "infos": [
      {
        "instance_id": "value"
      }
    ],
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
hcloud DAS ShowInstanceMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  das_metric_infos.[N].instance_id
    string    实例ID
  das_metric_infos.[N].threshold_index
    integer    阈值索引
  das_metric_infos.[N].instance_status
    string    实例状态
  das_metric_infos.[N].timestamp
    integer    指标采集时间戳
  das_metric_infos.[N].metrics
    object    指标数据
  das_metric_infos.[N].threshold_metrics
    object    阈值指标数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
