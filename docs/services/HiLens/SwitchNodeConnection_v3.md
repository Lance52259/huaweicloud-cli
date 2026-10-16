# SwitchNodeConnection

该API用于启用停用设备。被停用的设备将无法连接到云端服务，重新启用设备恢复连接。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}/action/{{action}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    path    设备启用/停用动作，启用（start）,停用（stop）
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
  --provider
    optional    string    query    服务提供者：ief或hilens，选择设备纳管到不同的平台。不填默认为hilens平台
```

## 请求示例

```bash
hcloud HiLens SwitchNodeConnection/v3 --cli-profile=profileName --project_id=value --action=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
