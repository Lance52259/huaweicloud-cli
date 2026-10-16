# ShowApp

本接口用于查询APP详情。

- 云服务：DIS（DIS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apps/{{app_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_name
    required    string    path    需要查询的App名称。
```

## 请求示例

```bash
hcloud DIS ShowApp --cli-profile=profileName --project_id=value --app_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_name
    string    App的名称。
  app_id
    string    App的唯一标识符。
  create_time
    integer    App创建的时间，单位毫秒。
  commit_checkpoint_stream_names.[N]
    array<string>    关联通道列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "bd6IPpvgiIflQPMpi9M",
  "app_name": "newstream",
  "commit_checkpoint_stream_names": [
    "newstream"
  ],
  "create_time": 1593569685875
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
