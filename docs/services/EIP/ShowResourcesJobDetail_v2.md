# ShowResourcesJobDetail

查询Job状态接口

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    批量操作返回的JOB ID
```

## 请求示例

```bash
hcloud EIP ShowResourcesJobDetail/v2 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    job id
  job_type
    string    job类型
  begin_time
    string    创建时间
  end_time
    string    创建完成时间
  status
    string    job状态
  error_code
    string    错误码
  fail_reason
    string    错误信息
  entities.sub_jobs.[N]
    array<object>    子job信息，类型与主job一致
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "2022-12-05T08:10:19.951Z",
  "end_time": "2022-12-05T08:10:21.864Z",
  "entities": {
    "sub_jobs": []
  },
  "error_code": null,
  "fail_reason": null,
  "job_id": "ff808082843684110184e155fdb36461",
  "job_type": "createBatchPublicip",
  "status": "SUCCESS"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
