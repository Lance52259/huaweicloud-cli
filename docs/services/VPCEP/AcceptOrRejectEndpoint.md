# AcceptOrRejectEndpoint

接受或者拒绝终端节点连接到当前的终端节点服务。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/connections/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --vpc_endpoint_service_id
    required    string    path    终端节点服务的ID。
  --action
    required    string    body    允许或拒绝连接。
     - receive：允许连接。
     - reject：拒绝连接。
  --endpoints.[N]
    required    array<string>    body    string类型。
```

## 请求示例

1. 执行 `hcloud VPCEP AcceptOrRejectEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPCEP AcceptOrRejectEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "endpoints": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

```bash
hcloud VPCEP AcceptOrRejectEndpoint --cli-profile=profileName --cli-jsonInput=request.json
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
"{\"connections\":[{\"id\":\"4189d3c2-8882-4871-a3c2-d380272eed83\",\"status\":\"accepted\",\"marker_id\":422321321312321321,\"domain_id\":\"6e9dfd51d1124e8d8498dce894923a0d\",\"created_at\":\"2022-04-14T09:35:47Z\",\"updated_at\":\"2022-04-14T09:36:47Z\"}]}或{\"error_code\": \"Endpoint.2013\"\"error_msg\": \"The endpoint does not belong to the endpoint service.\"}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
