# ListLogs

查询防火墙日志

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --end_time
    required    integer    body    **参数解释**：
    结束时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --limit
    required    integer    body    **参数解释**：
    每页显示个数
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --log_type
    required    string    body    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --start_time
    required    integer    body    **参数解释**：
    开始时间
    **约束限制**：
    不涉及
    **取值范围**：
    毫秒级时间戳
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    attack为攻击日志、acl 访问控制日志，flow 流量日志，url url日志
    **默认取值**：
    不涉及
  --filters.[N].field
    optional    string    body    **参数解释**：
    日志字段，如src_ip
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --filters.[N].operator
    optional    string    body    **参数解释**：
    操作符
    **约束限制**：
    不涉及
    **取值范围**：
    equal 等于
    not_equal 不等于
    contain 包含
    starts_with 以开始
    **默认取值**：
    不涉及
  --filters.[N].values.[N]
    optional    array<string>    body    **参数解释**：
    值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --log_id
    optional    string    body    **参数解释**：
    文档ID
    **约束限制**：
    第一页为空，其他页不为空
    **取值范围**：
    上一次查询最后一条数据的log_id
    **默认取值**：
    不涉及
  --next_date
    optional    integer    body    **参数解释**：
    下个日期
    **约束限制**：
    第一页为空，其他页不为空
    **取值范围**：
    查询流量日志时为上一次查询最后一条数据的end_time
    查询访问控制日志时为上一次查询最后一条数据的hit_time
    查询访问控制日志时为上一次查询最后一条数据的event_time
    查询URL日志时为上一次查询最后一条数据的hit_time
    **默认取值**：
    不涉及
  --offset
    optional    integer    body    **参数解释**：
    偏移量
    **约束限制**：
    第一页为空，其他页不为空
    **取值范围**：
    相对于上一页的偏移量
    **默认取值**：
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW ListLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListLogs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1742442512000,
    "filters": [
      {
        "field": "protocol",
        "operator": "equals",
        "values": [
          {}
        ]
      }
    ],
    "limit": 10,
    "log_id": "string",
    "log_type": "internet",
    "next_date": 0,
    "offset": 0,
    "start_time": 1742442512000,
    "type": "attack"
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW ListLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    条数
    **取值范围**：
    不涉及
  data.records.[N].app
    string    **参数解释**：
    应用
    **取值范围**：
    不涉及
  data.records.[N].bytes
    number    **参数解释**：
    流字节数，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].direction
    string    **参数解释**：
    会话方向
    **取值范围**：
    out2in 外到内访问
    in2out 内到外访问
  data.records.[N].dst_host
    string    **参数解释**：
    流字节数，访问控制日志和流量日志中存在
    **取值范围**：
    目的网址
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
  data.records.[N].end_time
    integer    **参数解释**：
    会话结束时间，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].log_id
    string    **参数解释**：
    日志ID，用于分页查询
    **取值范围**：
    不涉及
  data.records.[N].packets
    number    **参数解释**：
    流包数，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].protocol
    string    **参数解释**：
    协议
    **取值范围**：
    不涉及
  data.records.[N].src_ip
    string    **参数解释**：
    源Ip
    **取值范围**：
    不涉及
  data.records.[N].src_port
    integer    **参数解释**：
    源端口
    **取值范围**：
    不涉及
  data.records.[N].start_time
    integer    **参数解释**：
    会话开始时间，流量日志字段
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
    虚拟网关ID
    **取值范围**：
    不涉及
  data.records.[N].sctp_verification_tag
    integer    **参数解释**：
    sctp验证标签，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].sctp_is_handshake_flow
    string    **参数解释**：
    sctp握手流，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].qos_rule_id
    string    **参数解释**：
    qos规则ID，流量日志、访问控制日志存在
    **取值范围**：
    不涉及
  data.records.[N].qos_rule_name
    string    **参数解释**：
    qos规则名称，流量日志、访问控制日志存在
    **取值范围**：
    不涉及
  data.records.[N].qos_channel_id
    string    **参数解释**：
    qos通道ID，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].qos_channel_name
    string    **参数解释**：
    qos通道名称，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].qos_drop_packets
    number    **参数解释**：
    qos丢包数，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].qos_drop_bytes
    number    **参数解释**：
    qos丢弃字节，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].qos_rule_type
    integer    **参数解释**：
    qos规则类型，流量日志、访问控制日志存在
    **取值范围**：
    不涉及
  data.records.[N].qos_channel_type
    integer    **参数解释**：
    qos通道类型，流量日志字段
    **取值范围**：
    不涉及
  data.records.[N].action
    string    **参数解释**：
    动作，攻击日志、访问控制日志、URL日志存在
    **取值范围**：
    不涉及
  data.records.[N].url
    string    **参数解释**：
    url，URL日志字段
    **取值范围**：
    不涉及
  data.records.[N].hit_time
    integer    **参数解释**：
    命中时间，访问控制日志、URL日志存在
    **取值范围**：
    不涉及
  data.records.[N].rule_id
    string    **参数解释**：
    规则ID，访问控制日志、URL日志存在
    **取值范围**：
    不涉及
  data.records.[N].rule_name
    string    **参数解释**：
    规则名称，访问控制日志、URL日志存在
    **取值范围**：
    不涉及
  data.records.[N].rule_type
    integer    **参数解释**：
    规则类型，访问控制日志和URL日志字段
    **取值范围**：
    不涉及
  data.records.[N].attack_rule
    string    **参数解释**：
    规则类型，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].attack_rule_id
    string    **参数解释**：
    攻击规则ID，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].attack_type
    string    **参数解释**：
    攻击类型，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].event_time
    integer    **参数解释**：
    事件时间，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].level
    string    **参数解释**：
    攻击等级，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].packet
    string    **参数解释**：
    规则载荷，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].source
    string    **参数解释**：
    攻击来源，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].real_ip
    string    **参数解释**：
    真实IP，攻击日志字段
    **取值范围**：
    不涉及
  data.records.[N].tag
    integer    **参数解释**：
    标签类型，攻击日志字段
    **取值范围**：
    1 WAF回源IP
  data.total
    integer    **参数解释**：
    记录总数
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 1000,
    "records": [
      {
        "app": "DNS",
        "bytes": 87,
        "direction": "in2out",
        "dst_ip": "100.85.219.117",
        "dst_port": 53,
        "end_time": 1751963431000,
        "log_id": "73861",
        "packets": 1,
        "protocol": "UDP",
        "src_ip": "100.93.2.30",
        "src_port": 55637,
        "start_time": 1751963369000
      }
    ],
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
