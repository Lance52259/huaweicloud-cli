# UpdateFactoryJobName

对作业名称进行重命名操作。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/factory/jobs/{{job_name}}/rename`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID
  --job_name
    required    string    path    作业名
  --name
    required    string    body    作业名称
```

## 请求示例

```bash
hcloud DataArtsStudio UpdateFactoryJobName --cli-profile=profileName --project_id=value --workspace=value --job_name=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    取值为true或者false
  status_code
    integer    200表示成功返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "status_code": 200
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
