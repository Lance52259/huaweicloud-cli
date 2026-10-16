# AttachEip

为实例下的节点绑定弹性公网IP。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/nodes/{{node_id}}/bind-eip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    需要绑定公网IP的节点ID。集群实例选择mongos节点，副本集实例选择primary或者secondary节点。
  --public_ip
    required    string    body    公网IP。
  --public_ip_id
    required    string    body    公网IP的ID。
```

## 请求示例

```bash
hcloud DDS AttachEip --cli-profile=profileName --project_id=value --node_id=value --public_ip=value --public_ip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
  node_id
    string    节点ID。
  node_name
    string    节点名称。
  public_ip_id
    string    公网IP的ID。
  public_ip
    string    公网IP。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
