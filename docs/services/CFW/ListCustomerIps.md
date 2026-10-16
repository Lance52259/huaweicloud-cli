# ListCustomerIps

查看自定义IPS规则列表

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ips/custom-rule`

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
  --limit
    required    integer    query    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
    不涉及
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量，表示查询该偏移量后面的记录
    **约束限制**：
    不涉及
    **取值范围**：
    0 - 1024
    **默认取值**：
    不涉及
  --action_type
    optional    integer    query    **参数解释**：
    自定义IPS规则执行动作,仅更新自定义IPS规则场景下需要设置，其他场景无需设置
    **约束限制**：
      不涉及
    **取值范围**：
    0：只记录日志
    1：重置/拦截
    **默认取值**：
      不涉及
  --affected_os
    optional    integer    query    **参数解释**：
    影响操作系统
    **约束限制**：
    不涉及
    **取值范围**：
    0：ANY
    1：Windows
    2：Linux
    3：FreeBSD
    4：Solaris
    5：Other Unix
    6：网络设备
    7：Mac OS
    8：IOS
    9：Android
    10：Others
    **默认取值**：
    不涉及
  --attack_type
    optional    integer    query    **参数解释**：
    攻击类型
    **约束限制**：
    不涉及
    **取值范围**：
    1：访问控制
    2：漏洞扫描
    3：邮件攻击
    4：漏洞攻击
    5：Web攻击
    6：密码攻击
    7：劫持攻击
    8：协议异常
    9：特洛伊木马
    10：蠕虫
    11：缓冲区溢出
    12：黑客工具
    13：间谍软件
    14：DDos泛洪
    15：应用层DDos攻击
    16：其他可疑行为
    17：可疑DNS活动
    18：网络钓鱼
    19：垃圾邮件
    20：其他攻击
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --ips_id
    optional    string    query    **参数解释**：
    ips规则ID， 可通过调用获取ips规则列表获取，通过data.records.ips_id获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --ips_name
    optional    string    query    **参数解释**：
    ips规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --object_id
    optional    string    query    **参数解释**：
    防护对象ID，该字段已废弃
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --protocol
    optional    integer    query    **参数解释**：
    协议类型
    **约束限制**：
    不涉及
    **取值范围**：
    1：FTP
    2：TELNET
    3：SMTP
    4：DNS_TCP
    5：DNS_UDP
    6：DHCP
    7：TFTP
    8：FINGER
    9：HTTP
    10：POP3
    11：SUNRPC_TCP
    12：SUNRPC_UDP
    13：NNTP
    14：MSRPC_TCP
    15：MSRPC_UDP
    16：NETBIOS_NAME_TCP
    17：NETBIOS_NAME_UDP
    18：NETBIOS_SMB
    19：NETBIOS_DATAGRAM
    20：IMAP4
    21：SNMP
    22：LDAP
    23：MSSQL
    24：ORACLE
    **默认取值**：
    不涉及
  --severity
    optional    integer    query    **参数解释**：
    严重程度
    **约束限制**：
    不涉及
    **取值范围**：
    0：致命
    1：高危
    2：中危
    3：低危
    **默认取值**：
    不涉及
  --software
    optional    integer    query    **参数解释**：
    影响软件
    **约束限制**：
    不涉及
    **取值范围**：
    0：ANY
    1：ADOBE
    2：APACHE
    3：APPLE
    4：CA
    5：CISCO
    6：GOOGLE_CHROME
    7：HP
    8：IBM
    9：IE
    10：IIS
    11：MC_AFEE
    12：MEDIA_PLAYER
    13：MICROSOFT_NET
    14：MICROSOFT_EDGE
    15：MICROSOFT_EXCHANGE
    16：MICROSOFT_OFFICE
    17：MICROSOFT_OUTLOOK
    18：MICROSOFT_SHARE_POINT
    19：MICROSOFT_WINDOWS
    20：MOZILLA
    21：MSSQL
    22：MYSQL
    23：NOVELL
    24：ORACLE
    25：SAMBA
    26：SAMSUNG
    27：SAP
    28：SCADA
    29：SQUID
    30：SUN
    31：SYMANTEC
    32：TREND_MICRO
    33：VMWARE
    34：WORD_PRESS
    35：Others  
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListCustomerIps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListCustomerIps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action_type": 1,
    "affected_os": 1,
    "attack_type": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ips_id": "value",
    "ips_name": "value",
    "limit": 1,
    "object_id": "value",
    "offset": 1,
    "protocol": 1,
    "severity": 1,
    "software": 1
  }
}
```

```bash
hcloud CFW ListCustomerIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.limit
    integer    **参数解释**：
    查询返回记录的数量限制
    **约束限制**：
      不涉及
    **取值范围**：
    1-1024
    **默认取值**：
      不涉及
  data.offset
    integer    **参数解释**：
    偏移量，表示查询该偏移量后面的记录
    **约束限制**：
      不涉及
    **取值范围**：
    0 - 1024
    **默认取值**：
      不涉及
  data.records.[N].action
    integer    **参数解释**：
    自定义IPS规则执行动作,仅更新自定义IPS规则场景下需要设置，其他场景无需设置
    **约束限制**：
      不涉及
    **取值范围**：
    0：只记录日志
    1：重置/拦截
    **默认取值**：
      不涉及
  data.records.[N].affected_os
    integer    **参数解释**：
    影响操作系统
    **约束限制**：
      不涉及
    **取值范围**：
      0：ANY
      1：Windows
      2：Linux
      3：FreeBSD
      4：Solaris
      5：Other Unix
      6：网络设备
      7：Mac OS
      8：IOS
      9：Android
      10：Others  
    **默认取值**：
      不涉及
  data.records.[N].attack_type
    integer    **参数解释**：
    攻击类型
    **约束限制**：
    不涉及
    **取值范围**：
    1：访问控制
    2：漏洞扫描
    3：邮件攻击
    4：漏洞攻击
    5：Web攻击
    6：密码攻击
    7：劫持攻击
    8：协议异常
    9：特洛伊木马
    10：蠕虫
    11：缓冲区溢出
    12：黑客工具
    13：间谍软件
    14：DDos泛洪
    15：应用层DDos攻击
    16：其他可疑行为
    17：可疑DNS活动
    18：网络钓鱼
    19：垃圾邮件
    20：其他攻击
    **默认取值**：
    不涉及
  data.records.[N].config_status
    integer    **参数解释**：
    规则配置状态
    **约束限制**：
      不涉及
    **取值范围**：
    0：初始化
    1：配置中
    2：配置成功
    3：配置失败
    **默认取值**：
      不涉及
  data.records.[N].content
    string    **参数解释**：
    匹配IPS攻击的内容
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.records.[N].dst_port_type
    integer    **参数解释**：
    端口操作类型
    **约束限制**：
      不涉及
    **取值范围**：
    -1：Any
    0：包含
    1：排除
    **默认取值**：
      不涉及
  data.records.[N].dst_ports
    string    **参数解释**：
    端口
    **约束限制**：
      不涉及
    **取值范围**：
    1 - 65535
    **默认取值**：
      不涉及
  data.records.[N].ips_cfw_id
    string    **参数解释**：
    cfw侧自定义IPS规则id
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  data.records.[N].ips_id
    string    **参数解释**：
    ips规则ID， 可通过调用获取ips规则列表获取，通过data.records.ips_id获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].ips_name
    string    **参数解释**：
    ips规则名称
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.records.[N].protocol
    integer    **参数解释**：
    协议类型
    **约束限制**：
      不涉及
    **取值范围**：
      1：FTP
      2：TELNET
      3：SMTP
      4：DNS_TCP
      5：DNS_UDP
      6：DHCP
      7：TFTP
      8：FINGER
      9：HTTP
      10：POP3
      11：SUNRPC_TCP
      12：SUNRPC_UDP
      13：NNTP
      14：MSRPC_TCP
      15：MSRPC_UDP
      16：NETBIOS_NAME_TCP
      17：NETBIOS_NAME_UDP
      18：NETBIOS_SMB
      19：NETBIOS_DATAGRAM
      20：IMAP4
      21：SNMP
      22：LDAP
      23：MSSQL
      24：ORACLE
      **默认取值**：
      不涉及
  data.records.[N].severity
    integer    **参数解释**：
    严重程度
    **约束限制**：
    不涉及
    **取值范围**：
    0：致命
    1：高危
    2：中危
    3：低危
    **默认取值**：
    不涉及
  data.records.[N].software
    integer    **参数解释**：
    影响软件
    **约束限制**：
      不涉及
    **取值范围**：
    0：ANY
    1：ADOBE
    2：APACHE
    3：APPLE
    4：CA
    5：CISCO
    6：GOOGLE_CHROME
    7：HP
    8：IBM
    9：IE
    10：IIS
    11：MC_AFEE
    12：MEDIA_PLAYER
    13：MICROSOFT_NET
    14：MICROSOFT_EDGE
    15：MICROSOFT_EXCHANGE
    16：MICROSOFT_OFFICE
    17：MICROSOFT_OUTLOOK
    18：MICROSOFT_SHARE_POINT
    19：MICROSOFT_WINDOWS
    20：MOZILLA
    21：MSSQL
    22：MYSQL
    23：NOVELL
    24：ORACLE
    25：SAMBA
    26：SAMSUNG
    27：SAP
    28：SCADA
    29：SQUID
    30：SUN
    31：SYMANTEC
    32：TREND_MICRO
    33：VMWARE
    34：WORD_PRESS
    35：Others
    **默认取值**：
      不涉及
  data.records.[N].src_port_type
    integer    **参数解释**：
    端口操作类型
    **约束限制**：
      不涉及
    **取值范围**：
    -1：Any
    0：包含
    1：排除
    **默认取值**：
      不涉及
  data.records.[N].src_ports
    string    **参数解释**：
    端口
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.records.[N].group_id
    string    **参数解释**：
    集群ID
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.total
    integer    **参数解释**：
    自定义IPS规则数量
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "limit": 1000,
    "offset": 0,
    "records": [
      {
        "action": 0,
        "affected_os": 1,
        "attack_type": 1,
        "config_status": 2,
        "content": "content:\"test\";distance:0;within:65535;nocase;",
        "dst_port_type": 1,
        "dst_ports": "2",
        "ips_cfw_id": "3d42ef53-9b44-4d8c-b83e-b1cce27bd543",
        "ips_id": "350000",
        "ips_name": "自定义IPS",
        "protocol": 9,
        "severity": 0,
        "software": 1,
        "src_port_type": 0,
        "src_ports": "1"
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
