# ShowSecAppTaskStatus

查询移动应用安全任务状态

- 云服务：CodeArtsGovernance（CodeArtsGovernance）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secapp/task-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud CodeArtsGovernance ShowSecAppTaskStatus --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
  create_time
    string    创建任务的时间
  begin_time
    string    任务启动的时间
  end_time
    string    任务结束的时间
  task_status
    string    任务状态:
      * WAITING - 等待
      * RUNNING - 进行
      * SUCCESS - 完成
      * FAILURE - 失败
      * STOP - 停止
      * DELETED - 删除
  fail_reason
    string    任务失败时返回失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2022-12-06 17:14:03",
  "create_time": "2022-12-06 17:13:57",
  "end_time": "2022-12-06 17:47:19",
  "fail_reason": "",
  "task_id": "86fbaadb-32a8-4533-8927-e955520ce40e",
  "task_status": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
