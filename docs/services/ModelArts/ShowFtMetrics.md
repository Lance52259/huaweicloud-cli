# ShowFtMetrics

查询精调训练任务指标信息，如：训练loss等。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
```

## 请求示例

```bash
hcloud ModelArts ShowFtMetrics --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  loss
    object    训练loss信息
  eval_loss
    object    评测loss信息
  training_info
    object    训练预估时长信息
  train_process
    number    训练进度信息
  data.format_version
    string    固定值 "1.0"，标识数据格式版本
  data.timestamp
    string    文件生成时间，ISO 8601 格式（如 2026-07-18T10:30:00Z）
  data.metrics.[N].name_cn
    string    指标中文名称，如 训练指标、准确率，前端用作图例或列名
  data.metrics.[N].name_en
    string    指标英文名称，如 train_loss、val_accuracy，前端用作图例或列名
  data.metrics.[N].des_en
    string    指标中文解释，如 训练指标，前端用作针对指标进行释义
  data.metrics.[N].des_cn
    string    指标英文解释，如 train loss，前端用作针对指标进行释义
  data.metrics.[N].type
    string    指标绘图类型，可选 line（折线图）或 pie（饼图）、tabel（表格）、scalar（单值），可扩展 image 等
  data.metrics.[N].group
    string    逻辑分组，如 training、validation、test，可扩展，用于前端分栏或过滤
  data.metrics.[N].group_by.[N]
    array<string>    指定哪些数据点字段用于分组生成多个系列（如 ["layer","feature"]）
  data.metrics.[N].x_axis
    string    明确指定用作 X 轴的数据点字段名（如 "step"、"epoch"、"timestamp"）
  data.metrics.[N].tags.[N]
    array<string>    逻辑分组，如 表面loss，用于前端分组或过滤
  data.metrics.[N].unit
    string    单位，如 %、samples/sec，仅用于展示
  data.metrics.[N].data
    object    数据点数组，严格按时间/步序升序排列
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "train_process": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
