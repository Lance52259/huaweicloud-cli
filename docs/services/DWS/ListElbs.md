# ListElbs

查询集群可以关联的ELB列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/clusters/{{cluster_id}}/elbs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ListElbs --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elbs.[N].id
    string    **参数解释**：
    弹性负载均衡ID。
    **取值范围**：
    不涉及。
  elbs.[N].cluster_id
    string    **参数解释**：
    集群ID。
    **取值范围**：
    36位UUID。
  elbs.[N].name
    string    **参数解释**：
    弹性负载均衡名称。
    **取值范围**：
    不涉及。
  elbs.[N].description
    string    **参数解释**：
    弹性负载均衡描述。
    **取值范围**：
    不涉及。
  elbs.[N].vip_address
    string    **参数解释**：
    弹性负载均衡地址。
    **取值范围**：
    不涉及。
  elbs.[N].vip_subnet_id
    string    **参数解释**：
    子网ID。
    **取值范围**：
    不涉及。
  elbs.[N].tenant_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  elbs.[N].type
    string    **参数解释**：
    弹性负载均衡类型。
    **取值范围**：
    Internal：独享型。
    External：共享型。
  elbs.[N].admin_state_up
    boolean    **参数解释**：
    弹性负载均衡的管理状态。
    **取值范围**：
    true：使用中
    false：未使用
  elbs.[N].bandwidth
    integer    **参数解释**：
    带宽信息。
    **取值范围**：
    大于等于0的非负整数。
  elbs.[N].vpc_id
    string    **参数解释**：
    虚拟私有云ID。
    **取值范围**：
    不涉及。
  elbs.[N].ip_target_enable
    boolean    **参数解释**：
    是否支持跨vpc绑定。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "elbs": [
    {
      "admin_state_up": true,
      "bandwidth": 0,
      "cluster_id": "194408fa-9d41-435c-a140-91edcf5fe519",
      "description": "simple lb",
      "id": "1e6e0b66-6223-4523-bfd9-033c88b4ce9f",
      "ip_target_enable": true,
      "name": "loadbalancer5",
      "tenant_id": "0536cdee2200d5912f7cc00b877980f1",
      "type": "Internal",
      "vip_address": "",
      "vip_subnet_id": "374eca02-cfc4-4de7-8ab5-dbebf7d9a720",
      "vpc_id": "7f1222cb-e1b4-41c5-a594-8ea47de370e6"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
