# ShowFuncSnapshotState

查询函数快照制作状态。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/{{function_urn}}/snapshots/{{action}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    path    查询快照制作开关状态
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
```

## 请求示例

```bash
hcloud FunctionGraph ShowFuncSnapshotState --cli-profile=profileName --project_id=value --action=value --function_urn=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    string    快照制作状态
  code
    string    快照制作响应码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "xxx",
  "state": "enable"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "FSS.1051",
  "error_msg": "Not found the function"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
