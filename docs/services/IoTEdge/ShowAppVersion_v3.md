# ShowAppVersion

应用服务器可调用此接口查询应用版本详情。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/apps/{{app_id}}/versions/{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --version
    required    string    path    应用版本
```

## 请求示例

```bash
hcloud IoTEdge ShowAppVersion/v3 --cli-profile=profileName --project_id=value --app_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_id
    string    应用模板ID
  version
    string    应用版本
  values
    object    应用版本配置
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "string",
  "create_time": "string",
  "update_time": "string",
  "values": {},
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
