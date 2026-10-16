# DeleteDemoInfo

删除语音作业

- 云服务：VCM（VCM）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/services/audio-moderation/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    作业ID
```

## 请求示例

```bash
hcloud VCM DeleteDemoInfo --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  result
    string    返回结果
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IVA.0005",
  "error_msg": "The requested resource is NOT found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
