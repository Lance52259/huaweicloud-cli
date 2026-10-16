# CreateClusterNodesInstallCmd

生成安装集群节点的安装命令。

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clusters/{{cluster_id}}/nodes/install-cmd`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    边缘集群ID
  --node_info.[N].node_ip
    optional    string    body    节点IP
  --node_info.[N].node_name
    optional    string    body    节点名称
```

## 请求示例

```bash
hcloud IoTEdge CreateClusterNodesInstallCmd/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  cmd
    string    标准版节点安装/升级命令
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "cmd": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
