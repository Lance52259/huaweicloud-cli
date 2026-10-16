# ShowAttackTop

查询攻击日志TOP统计

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/top-attack`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    integer    query    **参数解释**：
    动作
    **约束限制**：
    不涉及
    **取值范围**：
    0 全部
    1 拦截
    **默认取值**：
    不涉及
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
    required    array<string>    query    **参数解释**：
    聚合类型
    **约束限制**：
    不涉及
    **取值范围**：
    src_region_id TOP外部攻击来源地区
    attack_type 攻击类型
    in_src_ip TOP内部攻击来源IP
    out_src_ip TOP外部攻击来源IP
    dst_port TOP被攻击端口
    dst_ip TOP攻击目的IP
    attack_rule TOP攻击规则
    src_ip TOP攻击来源IP
    level TOP威胁等级
    **默认取值**：
    不涉及
  --log_type
    required    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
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
  --range
    optional    integer    query    **参数解释**：
    时间范围 
    **约束限制**：
    不涉及
    **取值范围**：
    0为近一时 1近一天 2近七天  
    **默认取值**：
    不涉及
  --size
    optional    integer    query    **参数解释**：
    聚合条数
    **约束限制**：
    不涉及
    **取值范围**：
    0到10条
    **默认取值**：
    5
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

1. 执行 `hcloud CFW ShowAttackTop --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowAttackTop --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": 1,
    "end_time": 1,
    "fw_instance_id": "value",
    "item": [
      "value1"
    ],
    "log_type": "value",
    "range": 1,
    "size": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowAttackTop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.attack_rule.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.attack_rule.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.attack_rule.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.attack_type.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.attack_type.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.attack_type.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.dst_ip.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.dst_ip.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.dst_ip.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.dst_port.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.dst_port.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.dst_port.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.in_src_ip.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.in_src_ip.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.in_src_ip.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.level.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.level.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.level.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.out_src_ip.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.out_src_ip.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.out_src_ip.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.src_ip.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.src_ip.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.src_ip.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
  data.src_region_id.[N].count
    integer    **参数解释**：
    次数
    **取值范围**：
    不涉及
  data.src_region_id.[N].item
    string    **参数解释**：
    项
    **取值范围**：
    不涉及
  data.src_region_id.[N].item_id
    string    **参数解释**：
    项ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "attack_type": [
      {
        "count": 51,
        "item": "Vulnerability Exploit Attack",
        "item_id": "Vulnerability Exploit Attack"
      }
    ]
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
