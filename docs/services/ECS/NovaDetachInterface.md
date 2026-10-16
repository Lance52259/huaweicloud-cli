# NovaDetachInterface

根据指定的Port ID，从云服务器中卸载网卡。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/{{project_id}}/servers/{{server_id}}/os-interface/{{port_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    path    网卡Port ID。
    
    说明：
    当该ID为云服务器主网卡ID，将返回403。
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaDetachInterface --cli-profile=profileName --project_id=value --port_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
