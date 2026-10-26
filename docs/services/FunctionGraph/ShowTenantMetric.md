# ShowTenantMetric

获取函数流指标

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflow-statistic`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    结束时间，精确到ms的时间戳
  --metric_type
    optional    string    query    指标类型，为空或不在取值范围内时，查询所有指标。取值范围：totalCount 调用次数；errorCount 错误次数； averageDuration 运行时间；running 运行中个数；rejectCount  拒绝个数。
  --period
    optional    string    query    时间段，单位为分钟
  --start_time
    optional    string    query    开始时间，精确到ms的时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph ShowTenantMetric --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ShowTenantMetric --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "metric_type": "value",
    "period": "value",
    "start_time": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph ShowTenantMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
