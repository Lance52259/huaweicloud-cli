# ShowCustomerIpsInfo

功能说明：自定义IPS规则详情，特性:根据路径输入的IPS ID查看对应的自定义IPS详情

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/ips/custom-rule/{{ips_cfw_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ips_cfw_id
    required    string    path    **参数解释**：
    cfw侧自定义IPS规则id
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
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
  --object_id
    optional    string    query    **参数解释**：
    防护对象ID，该字段已废弃
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ShowCustomerIpsInfo --cli-profile=profileName --project_id=value --ips_cfw_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.action
    integer    **参数解释**：
    自定义IPS规则执行动作,仅更新自定义IPS规则场景下需要设置，其他场景无需设置
    **约束限制**：
      不涉及
    **取值范围**：
    0：只记录日志
    1：重置/拦截
    **默认取值**：
      不涉及
  data.group_id
    string    **参数解释**：
    防火墙集群id，参数已废弃
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.affected_os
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
  data.attack_type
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
  data.config_status
    integer    **参数解释**：
    规则状态
    **约束限制**：
    不涉及
    **取值范围**：
    0：初始化
    1：配置中
    2：配置成功
    3：配置失败
    **默认取值**：
      不涉及
  data.contents.[N].content
    string    **参数解释**：
    内容
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.contents.[N].depth
    integer    **参数解释**：
    匹配特征时，截止匹配的位置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.contents.[N].is_hex
    boolean    **参数解释**：
    报文内容是否为十六进制
    **约束限制**：
    不涉及
    **取值范围**：
    true： 是十六进制
    false： 不是十六进制
    **默认取值**：
      不涉及
  data.contents.[N].is_ignore
    boolean    **参数解释**：
    是否忽略大小写
    **约束限制**：
    不涉及
    **取值范围**：
    true： 忽略
    false： 不忽略
    **默认取值**：
      不涉及
  data.contents.[N].is_uri
    boolean    **参数解释**：
    是否匹配URL中跟“内容”一致的字段
    **约束限制**：
    不涉及
    **取值范围**：
    true： 匹配
    false： 不匹配
    **默认取值**：
      不涉及
  data.contents.[N].offset
    integer    **参数解释**：
    匹配特征时开始的位置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.contents.[N].relative_position
    integer    **参数解释**：
    匹配特征时，指定开始的位置
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.direction
    integer    **参数解释**：
    方向
    **约束限制**：
    不涉及
    **取值范围**：
    0：客户端到服务端
    1：服务端到客户端
    **默认取值**：
      不涉及
  data.dst_port.port_type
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
  data.dst_port.ports
    string    **参数解释**：
    端口
    **约束限制**：
      不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.ips_cfw_id
    string    **参数解释**：
    cfw侧自定义IPS规则id
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  data.ips_id
    string    **参数解释**：
    ips规则ID， 可通过调用获取ips规则列表获取，通过data.records.ips_id获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.ips_name
    string    **参数解释**：
    ips规则名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
      不涉及
  data.protocol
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
  data.severity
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
  data.software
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
  data.src_port.port_type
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
  data.src_port.ports
    string    **参数解释**：
    端口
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
    "action": 1,
    "affected_os": 0,
    "attack_type": 1,
    "config_status": 2,
    "contents": [
      {
        "content": "apitest",
        "depth": 65535,
        "is_hex": false,
        "is_ignore": true,
        "is_uri": false,
        "offset": 0,
        "relative_position": 0
      }
    ],
    "direction": -1,
    "dst_port": {
      "port_type": -1
    },
    "ips_cfw_id": "c059d198-5996-46dd-9ed8-83167e6babe8",
    "ips_id": "350020",
    "ips_name": "api验证可删可改",
    "protocol": 9,
    "severity": 0,
    "software": 0,
    "src_port": {
      "port_type": -1
    }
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
