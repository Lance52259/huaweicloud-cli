# ListExternalEntity

用户在指定边缘节点上查询外部实体列表

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-nodes/{{edge_node_id}}/externals`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    边缘节点ID
  --limit
    optional    integer    query    每页记录数，取值范围为非负整数，默认值为10
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

```bash
hcloud IoTEdge ListExternalEntity/v2 --cli-profile=profileName --project_id=value --edge_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  externals.[N].node_id
    string    节点ID
  externals.[N].space_id
    string    资源空间ID。此参数为非必选参数，存在多资源空间的用户需要使用该接口时，建议携带该参数指定创建的外部实体归属到IoDA哪个资源空间下的边缘节点设备下，否则创建的外部实体将会归属到默认资源空间下对应的边缘节点下,对应于IoDA的app_id.
  externals.[N].external_id
    string    外部实体ID
  externals.[N].protocol
    string    接入协议类型：MQTT，HTTP。
  externals.[N].connection_type
    string    连接类型(client和server)
  externals.[N].create_time
    string    创建时间
  externals.[N].last_modify_time
    string    最后修改时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "externals": [
    {
      "connection_type": "string",
      "create_time": "string",
      "external_id": "string",
      "last_modify_time": "string",
      "node_id": "string",
      "protocol": "string",
      "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
