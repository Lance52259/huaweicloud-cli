# DeleteTranscodingTaskByConsole

删除转码任务记录，只能删除状态为“已取消”，“转码成功”，“转码失败”的转码任务记录。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/transcodings/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --task_id
    required    integer    query    任务ID
```

## 请求示例

```bash
hcloud MPC DeleteTranscodingTaskByConsole --cli-profile=profileName --project_id=value --task_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10213",
  "error_msg": "Operation failed. The task is not in the final state."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
