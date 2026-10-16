# UpdateEdgeNodeStatus

启动停止边缘节点服务实例。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/services/{{service_id}}/nodes/{{node_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    边缘节点ID。在IEF上创建边缘节点后可得到。
  --service_id
    required    string    path    服务ID。
  --status
    required    string    body    服务状态，取值为：
    - running：running为启动节点实例，只有处于stopped状态的节点实例支持启动。
    - stopped：stopped为停止节点实例，只有处于running状态的节点实例支持停止。
```

## 请求示例

```bash
hcloud ModelArts UpdateEdgeNodeStatus --cli-profile=profileName --project_id=value --node_id=value --service_id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
