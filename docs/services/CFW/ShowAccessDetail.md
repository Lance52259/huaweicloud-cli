# ShowAccessDetail

查询访问控制统计详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/top-access-detail`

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
    top_deny_rule 命中拦截策略
    dst_ip 拦截目的IP
    src_ip 拦截源IP
    dst_port 拦截端口
    dst_region 拦截目的地区
    src_region 拦截源地区
    **默认取值**：
    不涉及
  --item_id
    required    string    query    **参数解释**：
    聚合对象
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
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

1. 执行 `hcloud CFW ShowAccessDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ShowAccessDetail --skeleton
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
    "item_id": "value",
    "log_type": "value",
    "range": 1,
    "start_time": 1,
    "vgw_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud CFW ShowAccessDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.all_session_count
    integer    **参数解释**：
    所有会话数
    **取值范围**：
    不涉及
  data.session_count
    integer    **参数解释**：
    会话数
    **取值范围**：
    不涉及
  data.dst_ip_count
    integer    **参数解释**：
    目的IP数量
    **取值范围**：
    不涉及
  data.dst_port_count
    integer    **参数解释**：
    目的端口数量
    **取值范围**：
    不涉及
  data.hit_count
    integer    **参数解释**：
    命中次数
    **取值范围**：
    不涉及
  data.protocol_count
    integer    **参数解释**：
    协议数量
    **取值范围**：
    不涉及
  data.recent_end_time
    integer    **参数解释**：
    结束时间
    **取值范围**：
    不涉及
  data.recent_start_time
    integer    **参数解释**：
    开始时间
    **取值范围**：
    不涉及
  data.record_total
    integer    **参数解释**：
    记录数量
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
  data.records.[N].url
    string    -
  data.records.[N].dst_host
    string    **参数解释**：
    目的域名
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
    目的地区ID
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
    目的城市ID
    **取值范围**：
    不涉及
  data.records.[N].dst_city_name
    string    **参数解释**：
    目的城市名称
    **取值范围**：
    不涉及
  data.records.[N].hit_time
    integer    **参数解释**：
    命中时间
    **取值范围**：
    不涉及
  data.records.[N].log_id
    string    -
  data.records.[N].protocol
    string    **参数解释**：
    协议
    **取值范围**：
    不涉及
  data.records.[N].rule_id
    string    **参数解释**：
    规则ID
    **取值范围**：
    不涉及
  data.records.[N].rule_name
    string    **参数解释**：
    规则名称
    **取值范围**：
    不涉及
  data.records.[N].rule_type
    integer    -
  data.records.[N].src_ip
    string    **参数解释**：
    源IP
    **取值范围**：
    不涉及
  data.records.[N].src_port
    integer    **参数解释**：
    源端口
    **取值范围**：
    不涉及
  data.records.[N].src_region_id
    string    **参数解释**：
    源地区ID
    **取值范围**：
    不涉及
  data.records.[N].src_region_name
    string    **参数解释**：
    源地区名称
    **取值范围**：
    不涉及
  data.records.[N].src_province_id
    string    **参数解释**：
    源省份ID
    **取值范围**：
    不涉及
  data.records.[N].src_province_name
    string    **参数解释**：
    源省份名称
    **取值范围**：
    不涉及
  data.records.[N].src_city_id
    string    **参数解释**：
    源城市ID
    **取值范围**：
    不涉及
  data.records.[N].src_city_name
    string    **参数解释**：
    源城市名称
    **取值范围**：
    不涉及
  data.records.[N].vgw_id
    string    **参数解释**：
    VGW　ID
    **取值范围**：
    不涉及
  data.records.[N].qos_rule_id
    string    -
  data.records.[N].qos_rule_name
    string    -
  data.records.[N].qos_rule_type
    integer    -
  data.rule_hit_count
    integer    **参数解释**：
    命中规则数
    **取值范围**：
    不涉及
  data.src_ip_count
    integer    **参数解释**：
    源IP数量
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "dst_ip_count": 1,
    "dst_port_count": 1,
    "hit_count": 3,
    "protocol_count": 1,
    "recent_end_time": 1751545553000,
    "recent_start_time": 1751545469000,
    "record_total": 3,
    "records": [
      {
        "action": "deny",
        "app": "HTTP",
        "dst_city_id": "Foshan",
        "dst_city_name": "Foshan",
        "dst_ip": "59.39.0.152",
        "dst_port": 80,
        "dst_province_id": "GD",
        "dst_province_name": "Guangdong",
        "dst_region_id": "CN",
        "dst_region_name": "中国",
        "hit_time": 1751545498000,
        "protocol": "TCP",
        "rule_id": "1ceb7988-b11b-4f1e-b7f1-1a807e9e89f3",
        "rule_name": "deny",
        "src_city_id": "Guangzhou",
        "src_city_name": "Guangzhou",
        "src_ip": "121.37.223.24",
        "src_port": 39948,
        "src_province_id": "GD",
        "src_province_name": "Guangdong",
        "src_region_id": "CN",
        "src_region_name": "中国"
      }
    ],
    "rule_hit_count": 1,
    "src_ip_count": 1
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
