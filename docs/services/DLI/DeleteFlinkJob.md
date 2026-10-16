# DeleteFlinkJob

删除任何状态的作业。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`DELETE /v1.0/{{project_id}}/streaming/jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    integer    path    作业ID。
```

## 请求示例

```bash
hcloud DLI DeleteFlinkJob --cli-profile=profileName --project_id=value --job_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "作业删除成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.17001",
  "error_msg": "作业id不存在请提供一个可用的jobId, jobId可以从数据湖探索服务的作业列表页获取"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
