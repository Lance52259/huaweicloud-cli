# ShowNewTaskStatus

用户查询指定的Anti-DDoS防护配置任务，得到任务当前执行的状态。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/query-task-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID（非负整数）的字符串
```

## 请求示例

```bash
hcloud AntiDDoS ShowNewTaskStatus/v2 --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_status
    string    任务状态，可选范围：
    - success: 表示成功
    - failed: 表示失败
    - waiting: 表示等待
    - running: 表示运行中
    - preprocess: 表示预处理
    - ready: 表示准备
  task_msg
    string    任务的附加信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_msg": "",
  "task_status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
