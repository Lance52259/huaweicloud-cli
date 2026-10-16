# ListAttackLogs

查询攻击日志

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cfw/logs/attack`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    integer    query    结束时间，以毫秒为单位的时间戳，如1718936272648
  --fw_instance_id
    required    string    query    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
  --limit
    required    integer    query    每页显示个数，范围为1-1024
  --start_time
    required    integer    query    开始时间，以毫秒为单位的时间戳，如1718936272648
  --action
    optional    string    query    动作包含permit，deny
  --app
    optional    string    query    规则应用类型包括：“HTTP”，“HTTPS”，“TLS1”，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”,“BGP”等。
  --attack_rule
    optional    string    query    入侵事件规则
  --attack_rule_id
    optional    string    query    入侵事件id
  --attack_type
    optional    string    query    参数解释：
    入侵事件类型
    约束限制：
    不涉及
    取值范围：
    Access Control：访问控制
    Vulnerability scanning：漏洞扫描
    Email attack：邮件攻击
    Vulnerability Attack：漏洞攻击
    Web attack：Web攻击
    password attack：密码攻击
    Hijacking attack：劫持攻击
    Protocol exception：协议异常
    Trojan horse：特洛伊木马
    worms：蠕虫
    Buffer Overflow：缓冲区溢出
    Hacking tools：黑客工具
    Spyware：间谍软件
    DDoS flooding：DDoS泛洪
    Application-layer DDoS attacks：应用层DDoS攻击
    Other suspicious behavior：其他可疑行为
    Suspicious DNS activity：可疑DNS活动
    Phishing：网络钓鱼
    Spam：垃圾邮件
    Others：其他攻击
    默认取值：
    不涉及
  --direction
    optional    string    query    方向，包含in2out，out2in
  --dst_city_name
    optional    string    query    目的城市名称
  --dst_host
    optional    string    query    目标主机
  --dst_ip
    optional    string    query    目的IP
  --dst_port
    optional    integer    query    目的端口号
  --dst_province_name
    optional    string    query    目的省份名称
  --dst_region_name
    optional    string    query    目的region名称
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --level
    optional    string    query    威胁等级，包括CRITICAL、HIGH、MEDIUM、LOW
  --log_id
    optional    string    query    文档ID,第一页为空，其他页不为空，其他页可取上一次查询最后一条数据的log_id
  --log_type
    optional    string    query    **参数解释**：
    日志类型
    **约束限制**：
    不涉及
    **取值范围**：
    internet为南北向日志、nat为nat场景日志，vpc为东西向日志，vgw为vgw场景日志
    **默认取值**：
    不涉及
  --next_date
    optional    integer    query    下个日期，当是第一页时为空，不是第一页时不为空，其他页可取上一次查询最后一条数据的event_time
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于0，首页时为空，非首页时不为空
  --protocol
    optional    string    query    协议类型，包含TCP, UDP，ICMP，ICMPV6等。
  --src_city_name
    optional    string    query    源城市名称
  --src_ip
    optional    string    query    源IP
  --src_port
    optional    integer    query    源端口号
  --src_province_name
    optional    string    query    源省份名称
  --src_region_name
    optional    string    query    源region名称
```

## 请求示例

1. 执行 `hcloud CFW ListAttackLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAttackLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "app": "value",
    "attack_rule": "value",
    "attack_rule_id": "value",
    "attack_type": "value",
    "direction": "value",
    "dst_city_name": "value",
    "dst_host": "value",
    "dst_ip": "value",
    "dst_port": 1,
    "dst_province_name": "value",
    "dst_region_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "level": "value",
    "limit": 1,
    "log_id": "value",
    "log_type": "value",
    "next_date": 1,
    "offset": 1,
    "protocol": "value",
    "src_city_name": "value",
    "src_ip": "value",
    "src_port": 1,
    "src_province_name": "value",
    "src_region_name": "value",
    "start_time": 1
  }
}
```

```bash
hcloud CFW ListAttackLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    返回攻击数据总数
  data.limit
    integer    每页显示个数，范围为1-1024
  data.records.[N].direction
    string    方向，包含in2out，out2in
  data.records.[N].action
    string    动作包含permit，deny
  data.records.[N].event_time
    integer    事件时间，以毫秒为单位的时间戳，如1718936272648
  data.records.[N].attack_type
    string    参数解释：
    入侵事件类型
    约束限制：
    不涉及
    取值范围：
    Access Control：访问控制
    Vulnerability scanning：漏洞扫描
    Email attack：邮件攻击
    Vulnerability Attack：漏洞攻击
    Web attack：Web攻击
    password attack：密码攻击
    Hijacking attack：劫持攻击
    Protocol exception：协议异常
    Trojan horse：特洛伊木马
    worms：蠕虫
    Buffer Overflow：缓冲区溢出
    Hacking tools：黑客工具
    Spyware：间谍软件
    DDoS flooding：DDoS泛洪
    Application-layer DDoS attacks：应用层DDoS攻击
    Other suspicious behavior：其他可疑行为
    Suspicious DNS activity：可疑DNS活动
    Phishing：网络钓鱼
    Spam：垃圾邮件
    Others：其他攻击
    默认取值：
    不涉及
  data.records.[N].attack_rule
    string    攻击规则
  data.records.[N].level
    string    威胁等级，包括CRITICAL、HIGH、MEDIUM、LOW
  data.records.[N].source
    string    来源
  data.records.[N].packet_length
    integer    报文长度
  data.records.[N].attack_rule_id
    string    攻击规则id
  data.records.[N].hit_time
    integer    命中时间，以毫秒为单位的时间戳，如1718936272648
  data.records.[N].log_id
    string    日志ID
  data.records.[N].src_ip
    string    源IP
  data.records.[N].src_port
    integer    源端口
  data.records.[N].dst_ip
    string    目的IP
  data.records.[N].dst_port
    integer    目的端口
  data.records.[N].protocol
    string    协议类型，包含TCP, UDP,ICMP,ICMPV6等。
  data.records.[N].packet
    string    攻击日志报文
  data.records.[N].app
    string    规则应用类型包括：“HTTP”，“HTTPS”，“TLS1”，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”,“BGP”等。
  data.records.[N].packetMessages.[N].hex_index
    string    16进制index
  data.records.[N].packetMessages.[N].hexs.[N]
    array<string>    16进制数列
  data.records.[N].packetMessages.[N].utf8_String
    string    utf_8字符串
  data.records.[N].src_region_id
    string    源区域id
  data.records.[N].src_region_name
    string    源区域名称
  data.records.[N].dst_region_id
    string    目的区域id
  data.records.[N].dst_region_name
    string    目的区域名称
  data.records.[N].src_province_id
    string    源省份id
  data.records.[N].src_province_name
    string    源省份名称
  data.records.[N].src_city_id
    string    源城市id
  data.records.[N].src_city_name
    string    源城市名称
  data.records.[N].dst_province_id
    string    目的省份id
  data.records.[N].dst_province_name
    string    目的省份名称
  data.records.[N].dst_city_id
    string    目的城市id
  data.records.[N].dst_city_name
    string    目的城市名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 10,
    "records": [
      {
        "action": "deny",
        "app": "HTTP",
        "attack_rule": "Tool Nmap Web Server Probe Detected",
        "attack_rule_id": "336154",
        "attack_type": "Web Attack",
        "direction": "out2in",
        "dst_city_id": "dst city id",
        "dst_city_name": "dst city name",
        "dst_ip": "100.95.148.49",
        "dst_port": 8080,
        "dst_province_id": "dst province id",
        "dst_province_name": "dst province name",
        "event_time": 1664146216000,
        "level": "MEDIUM",
        "log_id": "15591",
        "packet": "+hZUZMhV+hY/AaHMCABFKABpXPNAADAGof1kVe6QZF+UMcTQH5B0wdaz888+uoAYAOVyNQAAAQEICjrmikVb9JLCR0VUIC9uaWNlJTIwcG9ydHMlMkMvVHJpJTZFaXR5LnR4dCUyZWJhayBIVFRQLzEuMA0KDQo=",
        "packetMessages": [
          {
            "hex_index": "00000000",
            "hexs": [
              "16",
              "54",
              "64",
              "55",
              "16",
              "01",
              "08",
              "00",
              "45",
              "28"
            ],
            "utf8_String": ".\u0016Td.U.\u0016?.....E("
          },
          {
            "hex_index": "00000010",
            "hexs": [
              "00",
              "69",
              "5c",
              "f3",
              "40",
              "00",
              "30",
              "06",
              "a1",
              "fd",
              "64",
              "55",
              "ee",
              "90",
              "64",
              "5f"
            ],
            "utf8_String": ".i\\.@.0...dU.d_"
          },
          {
            "hex_index": "00000020",
            "hexs": [
              "94",
              "31",
              "c4",
              "d0",
              "1f",
              "90",
              "74",
              "c1",
              "d6",
              "b3",
              "f3",
              "cf",
              "3e",
              "ba",
              "80",
              "18"
            ],
            "utf8_String": ".1..\u001f.t.ֳ..\u003e..."
          },
          {
            "hex_index": "00000030",
            "hexs": [
              "00",
              "e5",
              "72",
              "35",
              "00",
              "00",
              "01",
              "01",
              "08",
              "0a",
              "3a",
              "e6",
              "8a",
              "45",
              "5b",
              "f4"
            ],
            "utf8_String": "..r5......:.E[."
          },
          {
            "hex_index": "00000040",
            "hexs": [
              "92",
              "c2",
              "47",
              "45",
              "54",
              "20",
              "2f",
              "6e",
              "69",
              "63",
              "65",
              "25",
              "32",
              "30",
              "70",
              "6f"
            ],
            "utf8_String": "..GET /nice%20po"
          },
          {
            "hex_index": "00000050",
            "hexs": [
              "72",
              "74",
              "73",
              "25",
              "32",
              "43",
              "2f",
              "54",
              "72",
              "69",
              "25",
              "36",
              "45",
              "69",
              "74",
              "79"
            ],
            "utf8_String": "rts%2C/Tri%6Eity"
          },
          {
            "hex_index": "00000060",
            "hexs": [
              "2e",
              "74",
              "78",
              "74",
              "25",
              "32",
              "65",
              "62",
              "61",
              "6b",
              "20",
              "48",
              "54",
              "54",
              "50",
              "2f"
            ],
            "utf8_String": ".txt%2ebak HTTP/"
          },
          {
            "hex_index": "00000070",
            "hexs": [
              "31",
              "2e",
              "30",
              "0d",
              "0a",
              "0d",
              "0a"
            ],
            "utf8_String": "1.0\r.\r."
          }
        ],
        "packet_length": 119,
        "protocol": "TCP",
        "source": "0",
        "src_city_id": "source city id",
        "src_city_name": "source city name",
        "src_ip": "100.85.238.144",
        "src_port": 50384,
        "src_province_id": "source province id",
        "src_province_name": "source province name"
      }
    ],
    "total": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "00500002",
  "error_msg": "时间间距错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
