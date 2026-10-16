# ShowWorkFlowMetric

获取指定函数流指标

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflow-statistic/{{workflow_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_urn
    required    string    path    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  --end_time
    optional    string    query    结束时间，精确到ms的时间戳
  --period
    optional    string    query    时间段，单位为分钟
  --start_time
    optional    string    query    开始时间，精确到ms的时间戳
```

## 请求示例

1. 执行 `hcloud FunctionGraph ShowWorkFlowMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ShowWorkFlowMetric --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "workflow_urn": "value"
  },
  "query": {
    "end_time": "value",
    "period": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud FunctionGraph ShowWorkFlowMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count.[N].timestamp
    integer    时间戳
  count.[N].value
    number    值
  duration.[N].timestamp
    integer    时间戳
  duration.[N].value
    number    值
  fail_count.[N].timestamp
    integer    时间戳
  fail_count.[N].value
    number    值
  running_count.[N].timestamp
    integer    时间戳
  running_count.[N].value
    number    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
