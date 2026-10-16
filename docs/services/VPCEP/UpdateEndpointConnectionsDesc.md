# UpdateEndpointConnectionsDesc

更新终端节点服务连接的终端节点的描述。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections/description`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务ID
  --connections.[N].description
    required    string    body    描述字段，支持中英文字母、数字等字符，不支持“<”或“>”字符。
  --connections.[N].id
    required    string    body    终端节点ID，UUID格式字符
```

## 请求示例

```bash
hcloud VPCEP UpdateEndpointConnectionsDesc --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value --connections.[N].description=value --connections.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connections.[N].id
    string    终端节点的ID，唯一标识。
  connections.[N].marker_id
    integer    终端节点的报文标识。
  connections.[N].created_at
    string    终端节点的创建时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].updated_at
    string    终端节点的更新时间。
    采用UTC时间格式，格式为：YYYY-MM-DDTHH:MM:SSZ
  connections.[N].domain_id
    string    用户的Domain ID。
  connections.[N].error.[N].error_code
    string    错误编码。
  connections.[N].error.[N].error_message
    string    错误信息。
  connections.[N].status
    string    终端节点的连接状态。
     - pendingAcceptance：待接受
     - creating：创建中
     - accepted：已接受
     - rejected：已拒绝
     - failed：失败
     - deleting：删除中
  connections.[N].description
    string    终端节点连接描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "created_at": "2022-04-14T02:09:08Z",
      "description": "终端节点节点2, 属于账户[7876999999999]abc_26",
      "domain_id": "05b5408a0a80d2b10f06c0184a774460",
      "id": "0d837f75-90d5-4528-bd11-5d974238ebca",
      "marker_id": 302008767,
      "status": "accepted",
      "updated_at": "2022-04-14T07:55:40Z"
    },
    {
      "created_at": "2022-04-14T01:59:31Z",
      "description": "终端节点节点1, 属于账户[0605767a3300d5762fb7c0186d9e1779]abc_26",
      "domain_id": "05b5408a0a80d2b10f06c0184a774460",
      "id": "0df78897-35b0-4a93-ad17-0bc0585f546b",
      "marker_id": 302001833,
      "status": "accepted",
      "updated_at": "2022-04-14T07:57:39Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
