# ShowCommand

查询命令详情

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/services/{{service_id}}/commands/{{command_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --command_id
    required    integer    path    命令ID
  --instance_id
    required    string    path    实例ID
  --service_id
    required    string    path    服务ID
```

## 请求示例

```bash
hcloud ROMA ShowCommand --cli-profile=profileName --project_id=value --command_id=1 --instance_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_id
    integer    命令所属服务id
  command_id
    integer    命令id
  command_name
    string    命令名称
  description
    string    命令描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "commandId": 6398,
  "commandName": "c1",
  "description": "asd",
  "serviceId": 10190
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
