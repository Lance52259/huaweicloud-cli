# ListDomainIpConfig

查询租户级IP白名单列表。在IP白名单的IP才能访问制品仓库，未配置IP白名单时，默认所有IP都可访问。该功能可用于保障制品仓库的安全，对访问IP进行严格控制。

- 云服务：CodeArtsArtifact（CodeArtsArtifact）
- 接口版本：v2
- 请求方式：`GET /cloudartifact/v5/domain/ipconfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    integer    query    **参数解释**:
    分页查询的页数。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值2147483647。
    **默认取值**:
    1
  --page_size
    optional    integer    query    **参数解释**:
    分页查询的每页数据量。
    **约束限制**:
    不涉及。
    **取值范围**:
    最小值1，最大值100。
    **默认取值**:
    10
```

## 请求示例

```bash
hcloud CodeArtsArtifact ListDomainIpConfig --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：
    请求成功或失败状态。
    **取值范围**：
    - success：请求成功。
    - error：请求失败。
  trace_id
    string    **参数解释**：
    请求ID，当前请求唯一标识。
    **取值范围**：
    数字及中划线（-）组成的字符串。
  result.total_records
    integer    **参数解释**:
    总记录数。
    **取值范围**:
    不涉及。
  result.total_pages
    integer    **参数解释**:
    总页数。
    **取值范围**:
    不涉及。
  result.data.[N].id
    integer    **参数解释**:
    id。
    **取值范围**:
    不涉及。
  result.data.[N].domain_id
    string    **参数解释**:
    租户id。
    **取值范围**:
    不涉及。
  result.data.[N].region
    string    **参数解释**:
    区域。
    **取值范围**:
    不涉及。
  result.data.[N].type
    string    **参数解释**:
    类型。
    **取值范围**:
    不涉及。
  result.data.[N].value
    string    **参数解释**:
    ip地址。
    **取值范围**:
    不涉及。
  result.data.[N].created
    integer    **参数解释**:
    创建时间。
    **取值范围**:
    不涉及。
  result.data.[N].updated
    integer    **参数解释**:
    更新时间。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "data": [
      {
        "created": 0,
        "domain_id": "string",
        "id": 0,
        "region": "string",
        "type": "string",
        "updated": 0,
        "value": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
