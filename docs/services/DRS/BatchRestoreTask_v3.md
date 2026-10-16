# BatchRestoreTask

在迁移过程中由于不确定因素导致迁移任务失败，可通过重试功能，重新提交迁移任务。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/jobs/batch-retry-task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].job_id
    required    string    body    任务ID
  --jobs.[N].is_sync_re_edit
    optional    boolean    body    再编辑之后启动，必填为true。
```

## 请求示例

```bash
hcloud DRS BatchRestoreTask/v3 --cli-profile=profileName --project_id=value --jobs.[N].job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].id
    string    任务id
  results.[N].status
    string    状态：success，failed
  results.[N].error_code
    string    错误码
  results.[N].error_msg
    string    错误信息
  count
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "results": [
    {
      "id": "140b5236-88ad-43c8-811c-1268453jb101",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
