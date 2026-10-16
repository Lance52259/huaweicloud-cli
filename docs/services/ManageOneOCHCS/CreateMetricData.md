# CreateMetricData

接收云服务或第三方组件上报的性能数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /V1.0/{{project_id}}/metric-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --[N].collect_time
    optional    integer    body    性能数据上报时间。
  --[N].metric.dimensions.[N].name
    optional    string    body    维度名称。
  --[N].metric.dimensions.[N].value
    optional    string    body    维度值。
  --[N].metric.metric_name
    optional    string    body    监控指标名称。
  --[N].metric.namespace
    optional    string    body    资源类型名称，例如SYS.ECS, SYS.EVS。
  --[N].ttl
    optional    integer    body    性能数据有效期。
  --[N].type
    optional    string    body    性能数据类型。
  --[N].unit
    optional    string    body    性能数据单位。
  --[N].value
    optional    number    body    性能数据值。
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS CreateMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS CreateMetricData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collect_time": 1,
    "metric": {
      "dimensions": [
        {
          "name": "value",
          "value": "value"
        }
      ],
      "metric_name": "value",
      "namespace": "value"
    },
    "ttl": 1,
    "type": "value",
    "unit": "value",
    "value": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS CreateMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
