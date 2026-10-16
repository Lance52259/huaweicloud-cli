# ListEndpointVpcs

查询终端节点VPC列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/vpcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个资源开始查询。
    **约束限制：**
    当设置marker不为空时，以marker为分页起始标识，offset不生效。
    **取值范围：**
    0~2147483647。
    **默认取值：**
    0
  --vpc_id
    optional    string    query    待查询的VPC的ID。
```

## 请求示例

```bash
hcloud DNS ListEndpointVpcs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  vpcs.[N].id
    string    VPC的ID，UUID形式的一个资源标识。
  vpcs.[N].inbound_endpoint_count
    integer    VPC下入站终端节点的数量。
  vpcs.[N].outbound_endpoint_count
    integer    VPC下出站终端节点的数量。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "total_count": 1
  },
  "vpcs": [
    {
      "id": "02443811-acf1-4c22-8f44-e3adf19f6097",
      "inbound_endpoint_count": 32
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
