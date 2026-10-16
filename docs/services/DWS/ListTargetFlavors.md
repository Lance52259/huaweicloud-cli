# ListTargetFlavors

查询支持变更的目标规格列表。接口返回的规格列表最多为20条。
**约束限制**：
无cluster_id时：可查询所有支持转换的目标规格，但是由于配额等原因，部分规格可能存在售罄无法使用。
存在cluster_id时：会自动关联此集群所在可用区下的配额充足的目标规格。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/flavors/{{flavor_id}}/target-flavors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --flavor_id
    required    string    path    **参数解释**：
    集群当前的规格ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cluster_id
    optional    string    query    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    此参数不传时，可查询所有支持转换的目标规格，但是由于配额等原因，部分规格可能存在售罄无法使用。
    传递集群ID时会自动关联此集群所在可用区下的配额充足的目标规格。
    **取值范围**：
    不涉及。
    **默认取值**：
    null
```

## 请求示例

```bash
hcloud DWS ListTargetFlavors --cli-profile=profileName --project_id=value --flavor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    规格数量。
    **取值范围**：
    不涉及。
  flavors.[N].id
    string    **参数解释**：
    规格ID。
    **取值范围**：
    不涉及。
  flavors.[N].name
    string    **参数解释**：
    规格编码。
    **取值范围**：
    不涉及。
  flavors.[N].vcpus
    string    **参数解释**：
    CPU数。
    **取值范围**：
    不涉及。
  flavors.[N].ram
    string    **参数解释**：
    内存数。
    **取值范围**：
    不涉及。
  flavors.[N].is_current_flavor
    boolean    **参数解释**：
    是否是当前规格。
    **取值范围**：
    不涉及。
  change_mode
    string    **参数解释**：
    规格变更模式。
    **约束限制**：
    不涉及。
    **取值范围**：
    - online：在线模式；
    - offline：离线模式；
    - all：在线模式、离线模式都支持。
    **默认取值**：
    offline
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "change_mode": "all",
  "count": 1,
  "flavors": [
    {
      "id": "4e26f8d5-d64f-458e-80e7-26680b46cd58",
      "is_current_flavor": false,
      "name": "dwsx2.xlarge",
      "ram": "32",
      "vcpus": "4"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
