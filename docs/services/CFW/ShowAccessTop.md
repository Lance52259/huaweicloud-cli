# ShowAccessTop

获取访问日志的TOP统计信息，如TOP命中规则等

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/access-top`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --item
    required    string    query    **参数解释**：
    聚合类型
    **约束限制**：
    不涉及
    **取值范围**：
    strategy_hit_info 策略的命中趋势
    strategy_dashboard 策略命中概览
    top_deny_rule TOP命中拦截策略
    dst_ip TOP拦截目的IP
    src_ip TOP拦截源IP
    dst_port TOP拦截端口
    dst_region TOP拦截目的地区
    src_region TOP拦截源地区
    **默认取值**：
    不涉及
  --direction
    optional    string    query    **参数解释**：
    会话方向
    **约束限制**：
    不涉及
    **取值范围**：
    in2out为出云方向 out2in为入云方向
    **默认取值**：
    不涉及
  --end_time
    optional    integer    query    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --log_type
    optional    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --range
    optional    integer    query    **参数解释**：
    时间范围 
    **约束限制**：
    不涉及
    **取值范围**：
    0为近一时 1近一天 2近七天  
    **默认取值**：
    不涉及
  --rule_id
    optional    array<string>    query    **参数解释**：
    规则ID列表
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --start_time
    optional    integer    query    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --vgw_id
    optional    array<string>    query    **参数解释**：
    VGW ID
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ShowAccessTop --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowAccessTop --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "direction": "value",
    "end_time": 1,
    "fw_instance_id": "value",
    "item": "value",
    "log_type": "value",
    "range": 1,
    "rule_id": [
      "value1"
    ],
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowAccessTop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.all_hit_rule_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.all_hit_rule_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.all_hit_rule_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.deny_count
    integer    **参数解释**：
    阻断次数
    **取值范围**：
    不涉及
  data.deny_top_one_acl_id
    string    **参数解释**：
    Top命中的阻断策略ID
    **取值范围**：
    不涉及
  data.deny_top_one_acl_name
    string    **参数解释**：
    Top命中的阻断策略名称
    **取值范围**：
    不涉及
  data.hit_count
    integer    **参数解释**：
    命中次数
    **取值范围**：
    不涉及
  data.in2out_deny_dst_ip_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.in2out_deny_dst_ip_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.in2out_deny_dst_ip_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.in2out_deny_dst_port_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.in2out_deny_dst_port_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.in2out_deny_dst_port_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.in2out_deny_dst_region_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.in2out_deny_dst_region_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.in2out_deny_dst_region_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.in2out_deny_src_ip_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.in2out_deny_src_ip_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.in2out_deny_src_ip_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.out2in_deny_dst_ip_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out2in_deny_dst_ip_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out2in_deny_dst_ip_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.out2in_deny_dst_port_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out2in_deny_dst_port_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out2in_deny_dst_port_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.out2in_deny_src_ip_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out2in_deny_src_ip_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out2in_deny_src_ip_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.out2in_deny_src_port_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out2in_deny_src_port_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out2in_deny_src_port_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.out2in_deny_src_region_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out2in_deny_src_region_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out2in_deny_src_region_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
  data.permit_count
    integer    **参数解释**：
    放行次数
    **取值范围**：
    不涉及
  data.permit_top_one_acl_id
    string    **参数解释**：
    高频命中的放行策略ID
    **取值范围**：
    不涉及
  data.permit_top_one_acl_name
    string    **参数解释**：
    高频命中的放行策略名称
    **取值范围**：
    不涉及
  data.records.[N].agg_time
    integer    **参数解释**：
    聚合时间
    **取值范围**：
    不涉及
  data.records.[N].deny_access_top_counts
    integer    **参数解释**：
    阻断数量
    **取值范围**：
    不涉及
  data.records.[N].permit_access_top_counts
    integer    **参数解释**：
    放行数量
    **取值范围**：
    不涉及
  data.records.[N].total_access_top_counts
    integer    **参数解释**：
    命中次数
    **取值范围**：
    不涉及
  data.top_deny_rule_list.[N].count
    string    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.top_deny_rule_list.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.top_deny_rule_list.[N].name
    string    **参数解释**：
    项名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "deny_count": 27,
    "deny_top_one_acl_id": "1ceb7988-b11b-4f1e-b7f1-1a807e9e89f3",
    "deny_top_one_acl_name": "deny",
    "hit_count": 4404,
    "permit_count": 4377,
    "permit_top_one_acl_id": "d1de06f0-dfe1-46e5-a50d-81a423b157a8",
    "permit_top_one_acl_name": "23333"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200007",
  "error_msg": "时间范围错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
