# ListElbsInfo

查询可用弹性负载均衡列表，该接口是对ELB提供的openapi的封装，针对DWS进行了部分筛选，且不含已经被其它dws集群绑定的弹性负载均衡器。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/elbs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --subnet_id
    optional    string    query    **参数解释**：
    子网ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --vpc_id
    optional    string    query    **参数解释**：
    虚拟私有云ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListElbsInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListElbsInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud DWS ListElbsInfo --cli-profile=profileName --cli-jsonInput=request.json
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
      "id": "f49170e1-be96-426a-8a53-952f6b82972f",
      "ip_target_enable": false,
      "name": "elb-y30024403-128clu",
      "vip_address": "192.168.142.236",
      "vpc_id": "301f66cf-af45-4b1c-b465-c2f0cc43f057"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
