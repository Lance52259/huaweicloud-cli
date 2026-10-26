# ShowAuraDataframeJob

查询Aura Dataframe Job信息。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/aura-dataframe-jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128的任意字符组合。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowAuraDataframeJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2026-07-28T10:00:00Z",
  "create_user": {
    "id": "user-001",
    "name": "analyst"
  },
  "description": "数据分析任务",
  "duration": 240,
  "end_time": "2026-07-28T10:05:00Z",
  "entrypoint": "obs://bucket/path/main.py",
  "execution_result": {
    "error_msg": null,
    "exit_code": 0
  },
  "id": "job-12345678",
  "name": "my-dataframe-job",
  "start_time": "2026-07-28T10:01:00Z",
  "status": "SUCCEEDED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
