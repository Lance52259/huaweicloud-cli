# EnableDisableEdgeNodes

启用停用边缘节点。被停用的边缘节点将无法连接到云端服务，可用该URI启用边缘节点恢复连接。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/nodes/{{node_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --node_id
    required    string    path    节点ID
  --node.action
    required    string    body    启用，停用边缘节点，支持start/stop
```

## 请求示例

```bash
hcloud IEF EnableDisableEdgeNodes --cli-profile=profileName --project_id=value --node_id=value --node.action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node.action
    string    启用，停用边缘节点，支持start/stop
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node": {
    "action": "start"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
