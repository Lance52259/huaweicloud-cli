# CheckAgent

检查应用一致性Agent状态

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/agent/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_status.[N].resource_id
    required    string    body    待检查资源ID
  --agent_status.[N].resource_type
    required    string    body    待检查的资源类型。当前支持的取值包含两个：OS::Nova::Server，该值代表保护的资源为云服务器，OS::Ironic::BareMetalServer，该值代表保护的资源为裸金属服务器。
  --agent_status.[N].resource_name
    optional    string    body    待检查资源name
```

## 请求示例

```bash
hcloud CBR CheckAgent --cli-profile=profileName --project_id=value --agent_status.[N].resource_id=value --agent_status.[N].resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_status.[N].code
    integer    agent无法连接的错误码
  agent_status.[N].installed
    boolean    agent是否安装
  agent_status.[N].is_old
    boolean    agent是否为老版本
  agent_status.[N].message
    string    agent无法连接的错误信息
  agent_status.[N].resource_id
    string    资源ID
  agent_status.[N].version
    string    agent版本号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_status": [
    {
      "code": null,
      "installed": false,
      "is_old": null,
      "message": null,
      "resource_id": "6c0e29fc-5eaa-4f76-af9e-cc79895f70d7",
      "version": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
