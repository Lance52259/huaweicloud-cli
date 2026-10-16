# ShowJob

该接口用于查询异步任务的执行情况，比如查询创建桌面任务的执行状态。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspace-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud Workspace ShowJob --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    任务ID。
  job_type
    string    任务类型。
  begin_time
    string    任务开始时间。
  end_time
    string    任务结束时间。
  status
    string    任务状态。
  job_error_code
    string    任务错误码。
  fail_reason
    string    任务失败原因。
  sub_jobs_total
    integer    子任务总数。
  sub_jobs.[N].id
    string    子任务ID。
  sub_jobs.[N].job_type
    string    任务类型。
  sub_jobs.[N].entities.desktop_id
    string    桌面ID。
  sub_jobs.[N].entities.product_id
    string    套餐ID。
  sub_jobs.[N].entities.user_name
    string    用户名。
  sub_jobs.[N].entities.desktop_name
    string    桌面名称。
  sub_jobs.[N].entities.ip_address
    string    ip地址。
  sub_jobs.[N].begin_time
    string    任务创建时间。
  sub_jobs.[N].end_time
    string    任务结束时间。
  sub_jobs.[N].status
    string    任务状态。
  sub_jobs.[N].error_code
    string    任务执行失败时的错误码。
  sub_jobs.[N].fail_reason
    string    任务失败原因。
  sub_jobs.[N].host
    string    任务执行的服务器IP。
  sub_jobs.[N].project_id
    string    项目ID。
  sub_jobs.[N].job_id
    string    任务ID。
  sub_jobs.[N].process
    integer    任务进度。
  sub_jobs.[N].attach_user
    string    关联用户。
  sub_jobs.[N].entity
    string    操作对象。
  sub_jobs.[N].ip_address
    string    ip地址。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2025-04-28T09:53:55Z",
  "end_time": "2025-04-28T10:01:46Z",
  "id": "3eeb93ab-3bd0-431e-8260-94733f216785",
  "job_type": "createDesktops",
  "status": "COMPLETE",
  "sub_jobs": [
    {
      "begin_time": "2025-04-28T09:54:27Z",
      "end_time": "2025-04-28T10:01:45Z",
      "entities": {
        "desktop_id": "cf0a55ac-ca64-4e20-999c-ce9b68a80f61",
        "ip_address": "10.1.0.169",
        "product_id": "workspace.x86.ultimate.xlarge2",
        "user_name": "LOCAL\\dsa"
      },
      "error_code": "",
      "fail_reason": "",
      "id": "362767c6-691c-473d-b533-af80af26a00a",
      "job_id": "3eeb93ab-3bd0-431e-8260-94733f216785",
      "job_type": "createDesktops",
      "process": 100,
      "status": "SUCCESS"
    }
  ],
  "sub_jobs_total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
