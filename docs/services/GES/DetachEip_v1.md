# DetachEip

当无需继续使用EIP时，您可通过解绑EIP来释放网络资源。

- 云服务：GES（GES）
- 接口版本：v1
- 请求方式：`POST 08 /v1.0/{{project_id}}/graphs/{{graph_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_id
    required    string    path    图ID。
  --action_id
    required    string    query    图actionId
  --eipId
    required    string    body    弹性公网IP的ID。
```

## 请求示例

```bash
hcloud GES DetachEip/v1 --cli-profile=profileName --project_id=value --graph_id=value --action_id=value --eipId=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  errorMessage
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误信息。
  errorCode
    string    系统提示信息，执行成功时，字段可能为空。执行失败时，用于显示错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "errorCode": "GES.8011",
  "errorMessage": "graph [demo] is not found"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
