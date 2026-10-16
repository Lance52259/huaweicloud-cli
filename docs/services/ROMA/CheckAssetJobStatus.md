# CheckAssetJobStatus

查询作业进度

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/assets/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --job_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud ROMA CheckAssetJobStatus --cli-profile=profileName --project_id=value --instance_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    作业ID
  type
    string    作业类型
  status
    string    作业状态
    - RUNNING : 作业正在执行
    - SUCCEEDED : 作业执行成功，对于导出作业，用户可以通过archive_id来下载资产包
    - FAILED : 作业执行失败，通过reason字段查看具体错误原因
  reasons.[N].resource_type
    string    资源类型
  reasons.[N].resource_name
    string    资源名称
  reasons.[N].error_code
    string    错误码
  reasons.[N].error_msg
    string    错误信息
  progress_percent
    number    作业进度百分比
  archive_id
    string    导出作业成功时，供下载的资产包ID
  begin_time
    string    作业开始时间
  end_time
    string    作业结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "archive_id": "string",
  "begin_time": "2019-12-06T06:49:04Z",
  "end_time": "2019-12-06T06:50:04Z",
  "id": "ff8080814dbd65d7014dbe0d84db0013",
  "progress_percent": 0.35,
  "reason": [
    {
      "error_code": "ROMA.00000101",
      "error_msg": "some error details here",
      "resource_name": "myApp",
      "resource_type": "application"
    }
  ],
  "status": "Running",
  "type": "exportAsset"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
