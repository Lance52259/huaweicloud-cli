# CreateEndpoint

创建终端节点。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --direction
    required    string    body    终端节点方向。
    取值：
    inbound，表示入站终端节点。
    outbound，表示出站终端节点。
  --ipaddresses.[N].subnet_id
    required    string    body    子网的ID。
  --name
    required    string    body    待创建的终端节点名称。
    取值范围：1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。
  --region
    required    string    body    当前子网所在的region。
  --ipaddresses.[N].ip
    optional    string    body    自定义IP地址，需在子网的网段内部。
```

## 请求示例

1. 执行 `hcloud DNS CreateEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS CreateEndpoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "direction": "value",
    "ipaddresses": [
      {
        "ip": "value",
        "subnet_id": "value"
      }
    ],
    "name": "value",
    "region": "value"
  }
}
```

```bash
hcloud DNS CreateEndpoint --cli-profile=profileName --cli-jsonInput=request.json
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
    "create_time": "2019-03-27T12:25:43.181",
    "direction": "inbound",
    "id": "ff80808169bf16c70169bf1d02270000",
    "ipaddress_count": 0,
    "name": "poi-1",
    "resolver_rule_count": 0,
    "status": "PENDING_CREATE",
    "update_time": "2019-03-27T12:25:43.181",
    "vpc_id": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
