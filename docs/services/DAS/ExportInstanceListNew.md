# ExportInstanceListNew

导出实例列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/export-instance-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_group
    required    string    body    数据库引擎类型
  --engine_type
    required    string    body    数据库引擎类型
  --instance_status
    required    string    body    实例状态，取值范围：normal（正常）、abnormal（异常）、metricAbnormal（指标异常）、dataDiskFull（磁盘不足）、all（所有）
  --metric_names.[N]
    optional    array<string>    body    指标名称
  --order_value
    optional    string    body    排序条件
```

## 请求示例

1. 执行 `hcloud DAS ExportInstanceListNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ExportInstanceListNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "engine_group": "value",
    "engine_type": "value",
    "instance_status": "value",
    "metric_names": [
      {}
    ],
    "order_value": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ExportInstanceListNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    导出的实例总数
  instance_infos.[N].instance_id
    string    实例ID
  instance_infos.[N].instance_name
    string    实例名称
  instance_infos.[N].instance_status
    string    实例状态
  instance_infos.[N].metrics.{*}
    number    指标信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
