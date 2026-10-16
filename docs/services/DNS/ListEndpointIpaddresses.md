# ListEndpointIpaddresses

查询终端节点下的IP地址列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/endpoints/{{endpoint_id}}/ipaddresses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --endpoint_id
    required    string    path    终端节点ID。
```

## 请求示例

```bash
hcloud DNS ListEndpointIpaddresses --cli-profile=profileName --endpoint_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ipaddresses.[N].status
    string    **参数解释：**
    资源状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_DELETE：删除中
    - ERROR：失败
  ipaddresses.[N].id
    string    终端节点的ID，UUID形式的一个资源标识。
  ipaddresses.[N].ip
    string    IP地址信息。
  ipaddresses.[N].create_time
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  ipaddresses.[N].update_time
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  ipaddresses.[N].subnet_id
    string    子网ID。
  ipaddresses.[N].error_info
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ipaddresses": [
    {
      "create_time": "2019-03-27T19:45:41.181",
      "error_info": null,
      "id": "ff80808169be2efb0169bef85d740015",
      "ip": "192.168.0.11",
      "status": "ACTIVE",
      "subnet_id": "485620bd-482a-43e7-9718-410079f860e2",
      "update_time": "2019-03-27T19:45:42.181"
    },
    {
      "create_time": "2019-03-27T19:45:41.181",
      "error_info": null,
      "id": "ff80808169be2efb0169bef85d740014",
      "ip": "192.168.0.10",
      "status": "ACTIVE",
      "subnet_id": "485620bd-482a-43e7-9718-410079f860e2",
      "update_time": "2019-03-27T19:45:42.181"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
