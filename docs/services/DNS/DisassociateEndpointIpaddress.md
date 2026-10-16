# DisassociateEndpointIpaddress

终端节点解绑IP地址。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/endpoints/{{endpoint_id}}/ipaddresses/{{ipaddress_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    终端节点ID。
  --ipaddress_id
    required    string    path    IP地址ID。
```

## 请求示例

```bash
hcloud DNS DisassociateEndpointIpaddress --cli-profile=profileName --endpoint_id=value --ipaddress_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  endpoint.id
    string    终端节点的ID，UUID形式的一个资源标识。
  endpoint.name
    string    终端节点的名称。
  endpoint.direction
    string    终端节点方向。
    取值：
    inbound，表示入站终端节点。
    outbound，表示出站终端节点。
  endpoint.status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  endpoint.vpc_id
    string    终端节点所属的VPC ID。
  endpoint.ipaddress_count
    integer    该终端节点下的IP地址数量。
  endpoint.resolver_rule_count
    integer    该终端节点下的转发规则数量。
    仅创建出站终端节点时返回该参数。
  endpoint.create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  endpoint.update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "endpoint": {
    "create_time": "2019-03-27T11:45:41.724",
    "direction": "inbound",
    "id": "ff80808169be2efb0169bef85d720013",
    "ipaddress_count": 3,
    "name": "NULL",
    "resolver_rule_count": 0,
    "status": "ACTIVE",
    "update_time": "2019-03-27T11:45:41.724",
    "vpc_id": "dd2a1ce7-fa36-48d1-b6ac-6623bc7c306b"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
