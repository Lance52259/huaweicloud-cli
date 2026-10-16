# ShowAttackDetail

查询攻击日志统计详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/attack-detail`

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
    required    string    query    **参数解释**：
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
  --value
    required    string    query    **参数解释**：
    统计对象
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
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

1. 执行 `hcloud CFW ShowAttackDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowAttackDetail --skeleton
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
    "item": "value",
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "value": "value",
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowAttackDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.app_count
    integer    **参数解释**：
    应用数量
    **取值范围**：
    不涉及
  data.attack_rule_count
    integer    **参数解释**：
    攻击规则数量
    **取值范围**：
    不涉及
  data.attack_type_count
    integer    **参数解释**：
    攻击类型数量
    **取值范围**：
    不涉及
  data.count
    integer    **参数解释**：
    攻击次数
    **取值范围**：
    不涉及
  data.dst_ip_count
    integer    **参数解释**：
    目的IP数量
    **取值范围**：
    不涉及
  data.dst_port_count
    integer    **参数解释**：
    攻击端口数量
    **取值范围**：
    不涉及
  data.end_time
    integer    **参数解释**：
    结束时间
    **取值范围**：
    不涉及
  data.records.[N].action
    string    **参数解释**：
    动作
    **取值范围**：
    不涉及
  data.records.[N].app
    string    **参数解释**：
    应用
    **取值范围**：
    不涉及
  data.records.[N].attack_rule
    string    **参数解释**：
    攻击规则
    **取值范围**：
    不涉及
  data.records.[N].attack_rule_id
    string    **参数解释**：
    攻击规则ID
    **取值范围**：
    不涉及
  data.records.[N].attack_type
    string    **参数解释**：
    攻击类型
    **取值范围**：
    不涉及
  data.records.[N].direction
    string    **参数解释**：
    攻击方向
    **取值范围**：
    不涉及
  data.records.[N].dst_ip
    string    **参数解释**：
    目的IP
    **取值范围**：
    不涉及
  data.records.[N].dst_port
    integer    **参数解释**：
    目的端口
    **取值范围**：
    不涉及
  data.records.[N].dst_region_id
    string    **参数解释**：
    目的地区Id
    **取值范围**：
    不涉及
  data.records.[N].dst_region_name
    string    **参数解释**：
    目的地区名称
    **取值范围**：
    不涉及
  data.records.[N].dst_province_id
    string    **参数解释**：
    目的省份ID
    **取值范围**：
    不涉及
  data.records.[N].dst_province_name
    string    **参数解释**：
    目的省份名称
    **取值范围**：
    不涉及
  data.records.[N].dst_city_id
    string    **参数解释**：
    目的城市Id
    **取值范围**：
    不涉及
  data.records.[N].dst_city_name
    string    **参数解释**：
    目的城市名称
    **取值范围**：
    不涉及
  data.records.[N].event_time
    integer    **参数解释**：
    发生时间
    **取值范围**：
    不涉及
  data.records.[N].level
    string    **参数解释**：
    危险等级
    **取值范围**：
    不涉及
  data.records.[N].protocol
    string    **参数解释**：
    协议
    **取值范围**：
    不涉及
  data.records.[N].source
    string    **参数解释**：
    来源
    **取值范围**：
    不涉及
  data.records.[N].src_ip
    string    **参数解释**：
    源IP
    **取值范围**：
    不涉及
  data.records.[N].real_ip
    string    **参数解释**：
    真实IP
    **取值范围**：
    不涉及
  data.records.[N].tag
    integer    **参数解释**：
    标签
    **取值范围**：
    不涉及
  data.records.[N].src_port
    integer    **参数解释**：
    源端口
    **取值范围**：
    不涉及
  data.records.[N].src_region_id
    string    **参数解释**：
    源地区Id
    **取值范围**：
    不涉及
  data.records.[N].src_region_name
    string    **参数解释**：
    源地区名称
    **取值范围**：
    不涉及
  data.records.[N].src_province_id
    string    **参数解释**：
    源省份Id
    **取值范围**：
    不涉及
  data.records.[N].src_province_name
    string    **参数解释**：
    源省份名称
    **取值范围**：
    不涉及
  data.records.[N].src_city_id
    string    **参数解释**：
    源城市Id
    **取值范围**：
    不涉及
  data.records.[N].src_city_name
    string    **参数解释**：
    源城市
    **取值范围**：
    不涉及
  data.records.[N].vgw_id
    string    **参数解释**：
    VGW Id
    **取值范围**：
    不涉及
  data.src_ip_count
    integer    **参数解释**：
    源IP数量
    **取值范围**：
    不涉及
  data.start_time
    integer    **参数解释**：
    开始时间
    **取值范围**：
    不涉及
  data.total
    integer    **参数解释**：
    总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "app_count": 1,
    "attack_rule_count": 1,
    "attack_type_count": 1,
    "count": 1,
    "dst_ip_count": 1,
    "dst_port_count": 1,
    "end_time": 1751014701000,
    "records": [
      {
        "action": "permit",
        "app": "UDP-ANY",
        "attack_rule": "Realtek Jungle SDK Command Injection Vulnerability (CVE-2021-35394)",
        "attack_rule_id": "806310",
        "attack_type": "Vulnerability Exploit Attack",
        "dst_city_id": "Guangzhou",
        "dst_city_name": "Guangzhou",
        "dst_ip": "121.37.223.24",
        "dst_port": 9034,
        "dst_province_id": "GD",
        "dst_province_name": "Guangdong",
        "dst_region_id": "CN",
        "dst_region_name": "中国",
        "event_time": 1751014701000,
        "level": "CRITICAL",
        "protocol": "UDP",
        "source": "predefined",
        "src_ip": "92.112.125.103",
        "src_port": 43533,
        "src_region_id": "US",
        "src_region_name": "美国",
        "tag": -1
      }
    ],
    "src_ip_count": 1,
    "start_time": 1751014701000,
    "total": 1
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
