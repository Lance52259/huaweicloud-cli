# ConfirmTrainingSegment

确认在线录音结果。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/voice-training-manage/user/training-segment`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --index
    required    integer    query    语句索引。
  --job_id
    required    string    query    任务id。
```

## 请求示例

```bash
hcloud MetaStudio ConfirmTrainingSegment --cli-profile=profileName --project_id=value --index=1 --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  confirm_result
    boolean    是否确认成功。
  unmatched_index_hit.[N]
    array<integer>    讲解不匹配的文本索引。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "confirm_result": false,
  "unmatched_index_hit": [
    4096
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
