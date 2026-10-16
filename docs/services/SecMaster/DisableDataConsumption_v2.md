# DisableDataConsumption

关闭实时消费

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables/{{table_id}}/consumption`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID
  --workspace_id
    required    string    path    工作空间ID
  --table_id
    required    string    body    表格id
```

## 请求示例

```bash
hcloud SecMaster DisableDataConsumption/v2 --cli-profile=profileName --project_id=value --table_id=value --workspace_id=value --table_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    实时消费的开关状态；enable-开启，disable-关闭
  access_point
    string    接入点域名信息(格式：{dataspace}.{endpoint})
  pipe_name
    string    数据管道名称
  subscription_name
    string    订阅名称
  table_id
    string    table表id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "disable"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
