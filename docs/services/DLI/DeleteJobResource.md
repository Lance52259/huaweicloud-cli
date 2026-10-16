# DeleteJobResource

该API用于删除某个project某个分组下的资源包

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`DELETE /v2.0/{{project_id}}/resources/{{resource_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_name
    required    string    path    资源名。
  --group
    optional    string    query    资源所在分组
```

## 请求示例

```bash
hcloud DLI DeleteJobResource --cli-profile=profileName --project_id=value --resource_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
