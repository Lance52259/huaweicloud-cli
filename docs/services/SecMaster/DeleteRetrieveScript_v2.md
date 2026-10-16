# DeleteRetrieveScript

删除检索脚本

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/retrieve-scripts/{{retrieve_script_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --retrieve_script_id
    required    string    path    检索脚本 ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster DeleteRetrieveScript/v2 --cli-profile=profileName --project_id=value --retrieve_script_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  script_id
    string    UUID
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "delete_time": 0,
  "script_id": "00000000-0000-0000-0000-000000000000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
