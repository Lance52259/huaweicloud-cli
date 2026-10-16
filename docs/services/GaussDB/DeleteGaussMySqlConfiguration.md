# DeleteGaussMySqlConfiguration

删除指定参数模板。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/configurations/{{configuration_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --configuration_id
    required    string    path    参数模板ID。
```

## 请求示例

```bash
hcloud GaussDB DeleteGaussMySqlConfiguration --cli-profile=profileName --project_id=value --configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configuration_id
    string    参数模板ID。
  configuration_name
    string    参数模板名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configuration_id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
  "configuration_name": "myparameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
