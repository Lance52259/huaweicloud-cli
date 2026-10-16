# ShowClusterResources

查询资源列表-企业版

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页记录数，默认值为10，取值区间为1-100
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --resource_group
    optional    string    query    查询资源组
```

## 请求示例

```bash
hcloud IoTEdge ShowClusterResources/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总记录数
  page_info.offset
    integer    页码
  page_info.limit
    integer    每页记录数
  resource_list.[N].resource_id
    string    资源id，添加资源时由边缘侧生成
  resource_list.[N].status
    string    资源状态，冻结:freeze、解冻:unfreeze、退订:delete。
  resource_list.[N].charging_rule
    string    计费规则
  resource_list.[N].type
    string    内部类型
  resource_list.[N].resource_name
    string    资源名称，由边缘侧生成。
  resource_list.[N].cloud_service_type
    string    公有云CBC上注册的服务类型英文名
  resource_list.[N].resource_type
    string    CBC上注册的资源类型编码。
  resource_list.[N].resource_spec_code
    string    资源规格编码
  resource_list.[N].associated_edge_cluster_id
    string    关联的边缘集群ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "page_info": {
    "limit": 10,
    "offset": 0
  },
  "resource_list": [
    {
      "associated_edge_cluster_id": null,
      "charging_rule": "pre_paid",
      "cloud_service_type": "hws.service.type.iotedge",
      "resource_id": "resource_id1",
      "resource_name": null,
      "resource_spec_code": "iotedge.enterprise.32vcpu.300device",
      "resource_type": "hws.resource.type.iotedge.campus",
      "status": "unfreeze",
      "type": "iotedge.enterprise.32vcpu.300device"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
