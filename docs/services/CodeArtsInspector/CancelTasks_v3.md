# CancelTasks

取消或重启网站漏洞扫描任务

- 云服务：CodeArtsInspector（CodeArtsInspector）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/webscan/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    对扫描任务的操作:
      * cancel - 取消扫描任务
      * restart - 重启扫描任务
  --task_id
    required    string    body    任务ID
```

## 请求示例

```bash
hcloud CodeArtsInspector CancelTasks/v3 --cli-profile=profileName --project_id=value --action=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info_code
    string    状态码:
      * success - 成功
      * failure - 失败
  info_description
    string    返回的提示信息
  task_id
    string    任务ID
  task_status
    string    任务状态:
      * running - 正在运行
      * success - 成功
      * canceled - 已取消
      * waiting - 正在等待
      * ready - 已就绪，排队中
      * failure - 失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info_code": "success",
  "info_description": "Operation succeeded",
  "task_id": "017281b97c9845b08174895992ba179643028",
  "task_status": "canceled"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
