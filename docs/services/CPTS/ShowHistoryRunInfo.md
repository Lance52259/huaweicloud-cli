# ShowHistoryRunInfo

查询PerfTest任务离线报告列表

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tasks/history-run-list/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    integer    path    任务id
```

## 请求示例

```bash
hcloud CPTS ShowHistoryRunInfo --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  log_list.[N].name
    string    名称
  log_list.[N].run_id
    number    报告id
  log_list.[N].run_type
    number    任务类型（0：旧版本任务；1：融合版本任务）
  log_list.[N].start_time
    string    开始时间
  log_list.[N].end_time
    string    结束时间
  log_list.[N].continue_time
    number    继续时间
  log_list.[N].temp_names.[N].name
    string    名称
  log_list.[N].parallel
    boolean    任务间用例是否并行执行
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "log_list": [
    {
      "continue_time": 595,
      "end_time": "2022-07-20T17:11:52+08:00",
      "name": "temp_name_2022-07-20T17:01:57+08:00",
      "parallel": false,
      "run_id": 48105,
      "run_type": 1,
      "start_time": "2022-07-20T17:01:57+08:00",
      "temp_names": [
        {
          "name": "temp_name"
        }
      ]
    }
  ],
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
