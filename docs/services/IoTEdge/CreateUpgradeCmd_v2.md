# CreateUpgradeCmd

生成边缘节点升级命令，命令有效时间30分钟，超过后需要重新生成

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    节点id
```

## 请求示例

```bash
hcloud IoTEdge CreateUpgradeCmd/v2 --cli-profile=profileName --project_id=value --edge_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cmd
    string    标准版节点安装/升级命令
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cmd": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
