# ListTenantConfigs

查询租户个性配置列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tenant-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    optional    string    query    开关名称。
```

## 请求示例

```bash
hcloud Workspace ListTenantConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  function_configs.[N].id
    string    功能配置id。
  function_configs.[N].name
    string    功能配置名称。
  function_configs.[N].status
    string    功能配置开关的状态，表示开启还是关闭 ON/OFF。 - ON： 开启该功能 - OFF： 关闭该功能。
  function_configs.[N].values.[N].key
    string    配置项的键。
  function_configs.[N].values.[N].value
    string    配置项对应的值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "function_configs": [
    {
      "id": "xx"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
