# ShowJobDetail

获取指定ID的任务信息。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    任务ID。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowJobDetail --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.id
    string    任务ID
  job.name
    string    任务名称。
  job.status
    string    任务执行状态。
  job.created
    string    任务创建时间，格式为yyyy-mm-ddThh:mm:ssZ。
  job.ended
    string    任务结束时间，格式为yyyy-mm-ddThh:mm:ssZ。
  job.progress
    string    任务执行进度。
  job.instance.id
    string    实例ID。
  job.instance.name
    string    实例名称。
  job.fail_reason
    string    任务执行失败时的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job": {
    "created": "2021-07-12T09:22:04+0000",
    "ended": "2021-07-12T10:10:13+0000",
    "fail_reason": null,
    "id": "5cbb8a90-2253-4cff-8a13-49aa8f31dfb5",
    "instance": {
      "id": "b34f8c791f2643578510c093aa2351a8in14",
      "name": "gauss-c1a3"
    },
    "name": "CreateGaussDBV5Instance",
    "progress": "",
    "status": "Completed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
