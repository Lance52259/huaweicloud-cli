# ShowAutoSearchParamsAnalysis

获取超参敏感度分析结果的汇总表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/autosearch-parameter-analysis`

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
hcloud ModelArts ShowAutoSearchParamsAnalysis --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  header.[N]
    array<string>    超参搜索某个trial结果的字段信息。
  data.[N].[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    [
      "batch_size",
      "0.2443/0.3867"
    ],
    [
      "learning_rate",
      "0.6992/0.4040"
    ]
  ],
  "header": [
    "parameters",
    "the mean/std of importance"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
