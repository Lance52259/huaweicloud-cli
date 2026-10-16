# ShowJobInfo

查询租户Job执行结果

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    Job任务ID。
```

## 请求示例

```bash
hcloud DCS ShowJobInfo --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    Job任务ID
  job_type
    string    Job类型，取值范围：
      masterStandbySwapJob：主备倒换任务
      modifyClientIpTransJob：修改源ip透传
  status
    string    Job状态
  begin_time
    string    Job开始时间戳，单位为ms，格式为:1684191545379
  end_time
    string    Job开始时间戳，单位为ms，格式为:1684191548248
  fail_reason
    string    失败原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "1684191545379",
  "end_time": "1684191548248",
  "fail_resson": null,
  "job_id": "ff8080818822bbf70188235afc24141a",
  "job_type": "masterStandbySwapJob",
  "status": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
