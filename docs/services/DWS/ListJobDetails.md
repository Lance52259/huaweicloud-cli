# ListJobDetails

查询任务进度信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/job/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：
    任务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListJobDetails --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  job_name
    string    **参数解释**：
    任务名称。
    **取值范围**：
    不涉及。
  begin_time
    string    **参数解释**：
    任务开始时间。
    **取值范围**：
    不涉及。
  end_time
    string    **参数解释**：
    任务结束时间。
    **取值范围**：
    不涉及。
  status
    string    **参数解释**：
    任务当前状态。
    **取值范围**：
    - INIT：初始化。
    - WAITING：等待中。
    - RUNNING：运行中。
    - DELAY_SCHEDULED：延迟调度。
    - FAIL：失败。
    - SUCCESS：成功。
    - STOP：停止。
  failed_code
    string    **参数解释**：
    任务失败错误码。
    **取值范围**：
    不涉及。
  failed_detail
    string    **参数解释**：
    任务失败错误详情。
    **取值范围**：
    不涉及。
  progress
    string    **参数解释**：
    任务进度。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2022-11-09T20:25:00",
  "end_time": "2022-11-09T20:30:00",
  "failed_code": "CreateELBTask-fail:DWS.0114",
  "failed_detail": "DWS.0114:ELB private IP is not configured.",
  "job_id": "2c9080e88459fa44018459fbeb600001",
  "job_name": "ecfClusterElbCreateJob",
  "progress": "9%",
  "status": "FAIL"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
