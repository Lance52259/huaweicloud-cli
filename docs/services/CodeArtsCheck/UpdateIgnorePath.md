# UpdateIgnorePath

任务配置屏蔽目录

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/config-ignorepath`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --ignore_path_settings.[N].checkbox_status
    required    string    body    屏蔽状态，包括unchecked(不屏蔽)、all(全屏蔽)、half(半屏蔽)
  --ignore_path_settings.[N].file_path
    required    string    body    目录或文件路径
```

## 请求示例

```bash
hcloud CodeArtsCheck UpdateIgnorePath --cli-profile=profileName --project_id=value --task_id=value --ignore_path_settings.[N].checkbox_status=value --ignore_path_settings.[N].file_path=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
