# ListAclRules

查询防护规则

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/acl-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**：
    每页显示个数
    **约束限制**：
    必须为数字
    **取值范围**：
    1-1024
    **默认取值**：
    不涉及
  --object_id
    required    string    query    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志ID，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得
    **约束限制**：
    type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --offset
    required    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置
    **约束限制**：
    必须为数字
    **取值范围**：
    大于或等于0
    **默认取值**：
    不涉及
  --action_type
    optional    integer    query    **参数解释**：
    规则动作类型，用于区分规则对流量的动作
    **约束限制**：
    仅能使用数字0和1
    **取值范围**：
    0表示允许通行（permit），1表示拒绝通行（deny）
    **默认取值**：
    不涉及
  --address_type
    optional    integer    query    **参数解释**：
    IP地址的互联网协议类型，用于指定IP地址的互联网协议，由客户指定
    **约束限制**：
    不涉及
    **取值范围**：
    0表示IPv4，1表示IPv6
    **默认取值**：
    不涉及
  --application
    optional    string    query    **参数解释**：
    规则应用协议列表
    **约束限制**：
    不涉及
    **取值范围**：
    规则应用类型包括：“HTTP”，"HTTPS"，"TLS1"，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”，“BGP”等。
    **默认取值**：
    不涉及
  --destination
    optional    string    query    **参数解释**：
    目的地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --direction
    optional    integer    query    **参数解释**：
    规则方向，用于指定规则是从云上至云下，还是云下至云上
    **约束限制**：
    当规则type=0（互联网规则）或者type= 2（nat规则）时方向值必填
    **取值范围**：
    0表示外到内（云下到云上），1表示内到外（云上到云下），
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，配置后可根据企业项目过滤不同企业项目下的资产，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
     0
  --fw_instance_id
    optional    string    query    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --ip
    optional    string    query    **参数解释**：
    IP地址信息
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --name
    optional    string    query    **参数解释**：
    规则名称，由用户定义，用于标识规则
    **约束限制**：
    字符串长度为0到255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --service
    optional    string    query    **参数解释**：
    服务端口
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --source
    optional    string    query    **参数解释**：
    源地址。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --status
    optional    integer    query    **参数解释**：
    规则启用状态，用于区分规则是否启用
    **约束限制**：
    仅能使用数字0和1
    **取值范围**：
    0表示禁用，1表示启用
    **默认取值**：
    不涉及
  --tags_id
    optional    string    query    **参数解释**：
    规则标签id，创建规则时产生。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --type
    optional    integer    query    **参数解释**：
    规则类型，用于区分不同防护对象设置规则类型。
    **约束限制**：
    不涉及
    **取值范围**：
    0：互联网边界规则，源（source）和目的（destination）地址需要为公网IP或域名；
    1：VPC间规则，源（source）和目的（destination）地址需要为私有ip；
    2：NAT规则，源（source）地址需要为私网IP，目的地址为公网IP或域名。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW ListAclRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW ListAclRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action_type": 1,
    "address_type": 1,
    "application": "value",
    "destination": "value",
    "direction": 1,
    "enterprise_project_id": "value",
    "fw_instance_id": "value",
    "ip": "value",
    "limit": 1,
    "name": "value",
    "object_id": "value",
    "offset": 1,
    "service": "value",
    "source": "value",
    "status": 1,
    "tags_id": "value",
    "type": 1
  }
}
```

```bash
hcloud CFW ListAclRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.offset
    integer    **参数解释**：
    偏移量：指定返回记录的开始位置
    **取值范围**：
    大于或等于0
  data.limit
    integer    **参数解释**：
    每页显示个数
    **取值范围**：
    1-1024
  data.total
    integer    **参数解释**：
    查询规则列表总条数
    **取值范围**：
    大于0
  data.object_id
    string    **参数解释**：
    防护对象id，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志id，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得，type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
     **取值范围**：
     32位UUID
  data.up_rules_count
    integer    **参数解释**：
    顶部规则数量
    **取值范围**：
    不涉及
  data.records.[N].rule_id
    string    **参数解释**：
    规则ID
    **取值范围**：
    不涉及
  data.records.[N].order_id
    integer    **参数解释**：
    排序id
    **取值范围**：
    不涉及
  data.records.[N].applications.[N]
    array<string>    **参数解释**：
    应用列表
    **取值范围**：
    不涉及
  data.records.[N].address_type
    integer    参数解释：
    IP地址的互联网协议类型，用于指定IP地址的互联网协议，由客户指定
    约束限制：
    不涉及
    取值范围：
    0：IPv4
    1：IPv6
    默认取值：
    不涉及
  data.records.[N].name
    string    **参数解释**：
    规则名称
    **取值范围**：
    不涉及
  data.records.[N].direction
    integer    **参数解释**：
    规则方向
    **取值范围**：
    0：外到内1：内到外
  data.records.[N].action_type
    integer    **参数解释**：
    规则动作类型，用于区分规则对流量的动作
    **取值范围**：
    0表示允许通行（permit），1表示拒绝通行（deny）
  data.records.[N].status
    integer    **参数解释**：
    规则启用状态，用于区分规则是否启用
    **取值范围**：
    0表示禁用，1表示启用
  data.records.[N].description
    string    **参数解释**：
    规则描述，用于描述规则的用途。
    **取值范围**：
    不涉及
  data.records.[N].long_connect_time
    integer    **参数解释**：
    长连接时长（s）。
    **取值范围**：
    1-86400000。
  data.records.[N].long_connect_enable
    integer    **参数解释**：
    用于表示是否支持长连接。
    **取值范围**：
    0表示不支持，1表示支持
  data.records.[N].long_connect_time_hour
    integer    **参数解释**：
    长连接时长对应小时数（h）。
    **取值范围**：
    0-24000。
  data.records.[N].long_connect_time_minute
    integer    **参数解释**：
    长连接时长对应分钟数（min）。
    **取值范围**：
    0-60。
  data.records.[N].long_connect_time_second
    integer    **参数解释**：
    长连接时长对应秒数（s）。
    **取值范围**：
    0-60。
  data.records.[N].source.type
    integer    **参数解释**：
    地址输入类型，用于区分不同的输入类型
    **约束限制**：
    不涉及
    **取值范围**：
    0手动输入，1关联IP地址组，2域名，3地理位置，4域名组-应用型，5多对象，6域名组-网络型，7域名-应用型。
    **默认取值**：
    不涉及
  data.records.[N].source.address_type
    integer    **参数解释**：
    IP地址互联网协议类型，用于区分不同互联网协议
    **约束限制**：
    不涉及
    **取值范围**：
    地址类型0 IPv4，1 IPv6。
    **默认取值**：
    不涉及
  data.records.[N].source.address
    string    **参数解释**：
    IP地址信息，用于明确规则IP地址
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.address_set_id
    string    **参数解释**：
    关联IP地址组ID，用于明确规则IP地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.address_set_name
    string    **参数解释**：
    关联IP地址组名称，用于明确规则IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.domain_address_name
    string    **参数解释**：
    域名名称或引用域名组名称，用于明确规则引用域名或域名组名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.region_list_json
    string    **参数解释**：
    规则地域列表json值，用于明确规则引用地域名称列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.region_list.[N].region_id
    string    **参数解释**：
    区域ID，用于明确规则引用地域，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.region_list.[N].description_cn
    string    **参数解释**：
    区域中文描述，仅当区域为中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.region_list.[N].description_en
    string    **参数解释**：
    区域英文描述，仅当区域为非中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.region_list.[N].region_type
    integer    **参数解释**：
    区域类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：国家
    - 1：省份
    - 2：大洲
    **默认取值**：
    不涉及
  data.records.[N].source.domain_set_id
    string    **参数解释**：
    域名组id，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.domain_set_name
    string    **参数解释**：
    域名组名称，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.ip_address.[N]
    array<string>    **参数解释**：
    IP地址列表，用于明确规则引用IP地址列表。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.address_group.[N]
    array<string>    **参数解释**：
    地址组id列表，用于明确规则引用地址组id列表。地址组id可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为0自定义地址组。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].source.address_group_names.[N].address_set_type
    integer    地址组类型，0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
  data.records.[N].source.address_group_names.[N].name
    string    关联IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
  data.records.[N].source.address_group_names.[N].set_id
    string    关联IP地址组ID，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  data.records.[N].source.address_set_type
    integer    **参数解释**：
    地址组类型，用于明确规则引用地址组类型。
    **约束限制**：
    不涉及
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  data.records.[N].destination.type
    integer    **参数解释**：
    地址输入类型，用于区分不同的输入类型
    **约束限制**：
    不涉及
    **取值范围**：
    0手动输入，1关联IP地址组，2域名，3地理位置，4域名组-应用型，5多对象，6域名组-网络型，7域名-应用型。
    **默认取值**：
    不涉及
  data.records.[N].destination.address_type
    integer    **参数解释**：
    IP地址互联网协议类型，用于区分不同互联网协议
    **约束限制**：
    不涉及
    **取值范围**：
    地址类型0 IPv4，1 IPv6。
    **默认取值**：
    不涉及
  data.records.[N].destination.address
    string    **参数解释**：
    IP地址信息，用于明确规则IP地址
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.address_set_id
    string    **参数解释**：
    关联IP地址组ID，用于明确规则IP地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.address_set_name
    string    **参数解释**：
    关联IP地址组名称，用于明确规则IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.domain_address_name
    string    **参数解释**：
    域名名称或引用域名组名称，用于明确规则引用域名或域名组名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.region_list_json
    string    **参数解释**：
    规则地域列表json值，用于明确规则引用地域名称列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.region_list.[N].region_id
    string    **参数解释**：
    区域ID，用于明确规则引用地域，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.region_list.[N].description_cn
    string    **参数解释**：
    区域中文描述，仅当区域为中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.region_list.[N].description_en
    string    **参数解释**：
    区域英文描述，仅当区域为非中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.region_list.[N].region_type
    integer    **参数解释**：
    区域类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：国家
    - 1：省份
    - 2：大洲
    **默认取值**：
    不涉及
  data.records.[N].destination.domain_set_id
    string    **参数解释**：
    域名组id，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.domain_set_name
    string    **参数解释**：
    域名组名称，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.ip_address.[N]
    array<string>    **参数解释**：
    IP地址列表，用于明确规则引用IP地址列表。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.address_group.[N]
    array<string>    **参数解释**：
    地址组id列表，用于明确规则引用地址组id列表。地址组id可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为0自定义地址组。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].destination.address_group_names.[N].address_set_type
    integer    地址组类型，0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
  data.records.[N].destination.address_group_names.[N].name
    string    关联IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
  data.records.[N].destination.address_group_names.[N].set_id
    string    关联IP地址组ID，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
  data.records.[N].destination.address_set_type
    integer    **参数解释**：
    地址组类型，用于明确规则引用地址组类型。
    **约束限制**：
    不涉及
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  data.records.[N].service.type
    integer    服务输入类型，0为手动输入类型，1为自动输入类型
  data.records.[N].service.protocol
    integer    协议类型：TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1,手动类型不为空，自动类型为空
  data.records.[N].service.protocols.[N]
    array<integer>    协议列表，协议类型：TCP为6，UDP为17，ICMP为1，ICMPV6为58，ANY为-1,手动类型不为空，自动类型为空
  data.records.[N].service.source_port
    string    源端口
  data.records.[N].service.dest_port
    string    目的端口
  data.records.[N].service.service_set_id
    string    服务组id
  data.records.[N].service.service_set_name
    string    服务组名称
  data.records.[N].service.custom_service.[N].protocol
    integer    **参数解释**：
    协议类型，用于明确规则网络协议
    **约束限制**：
     RuleServiceDto.type为0时，此处不能为空。
    **取值范围**：
    - 6：TCP
    - 17：UDP
    - 1：ICMP
    - 58：ICMPV6
    - -1：Any
    **默认取值**：
    不涉及
  data.records.[N].service.custom_service.[N].source_port
    string    **参数解释**：
    源端口，会话发起方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.custom_service.[N].dest_port
    string    **参数解释**：
    目的端口，会话接收方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.custom_service.[N].description
    string    **参数解释**：
    服务组成员描述信息
    **约束限制**：
    字符串长度0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.custom_service.[N].name
    string    **参数解释**：
    服务（协议、源端口、目的端口）成员
    **约束限制**：
    字符串长度0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.service_group.[N]
    array<string>    服务组id列表
  data.records.[N].service.service_group_names.[N].name
    string    **参数解释**：
    服务（协议、源端口、目的端口）组的名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.service_group_names.[N].protocols.[N]
    array<integer>    **参数解释**：
    协议列表
    **约束限制**：
    不涉及
    **取值范围**：
    - 6：TCP
    - 17：UDP
    - 1：ICMP
    - 58：ICMPV6
    - -1：Any
    **默认取值**：
    不涉及
  data.records.[N].service.service_group_names.[N].service_set_type
    integer    **参数解释**：
    服务（协议、源端口、目的端口）组的类型
    **约束限制**：
    不涉及
    **取值范围**：
    0表示自定义服务组，1表示预定义服务组
    **默认取值**：
    不涉及
  data.records.[N].service.service_group_names.[N].set_id
    string    **参数解释**：
    服务组ID，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].service.service_set_type
    integer    服务组类型，0表示自定义服务组，1表示常用WEB服务，2表示常用远程登录和PING，3表示常用数据库
  data.records.[N].type
    integer    **参数解释**：
    规则类型，用于区分不同防护对象设置规则类型。
    **取值范围**：
    
    0：互联网边界规则，源（source）和目的（destination）地址需要为公网IP或域名；
    1：VPC间规则，源（source）和目的（destination）地址需要为私有ip；
    2：NAT规则，源（source）地址需要为私网IP，目的地址为公网IP或域名。
  data.records.[N].created_date
    string    **参数解释**：
    规则创建时间。
    **取值范围**：
    不涉及
  data.records.[N].modified_date
    string    **参数解释**：
    规则修改时间。
    **取值范围**：
    不涉及
  data.records.[N].last_open_time
    string    **参数解释**：
    规则最后开启时间。
    **取值范围**：
    不涉及
  data.records.[N].tag.tag_id
    string    **参数解释**：
    规则标签ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].tag.tag_key
    string    **参数解释**：
    规则标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.records.[N].tag.tag_value
    string    **参数解释**：
    规则标签值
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
    "limit": 10,
    "object_id": "cfebd347-b655-4b84-b938-3c54317599b2",
    "offset": 0,
    "records": [
      {
        "action_type": 0,
        "address_type": 0,
        "created_date": "2024-02-27 04:01:17",
        "description": "description",
        "destination": {
          "address": "0.0.0.0/0",
          "address_type": 0,
          "type": 0
        },
        "direction": 1,
        "last_open_time": "2024-02-27 04:01:17",
        "long_connect_enable": 0,
        "modified_date": "2024-02-27 04:01:17",
        "name": "eip_ipv4_n_w_allow",
        "order_id": 1000000,
        "rule_id": "ffe9af47-d893-483b-86e3-ee5242e8cb15",
        "service": {
          "dest_port": "0",
          "protocol": -1,
          "source_port": "0",
          "type": 0
        },
        "source": {
          "address_set_id": "48bfb09b-6f3a-4371-8ddb-05d5d7148bcc",
          "address_set_name": "ip_group",
          "address_type": 0,
          "type": 1
        },
        "status": 1,
        "type": "0"
      }
    ],
    "total": 1,
    "up_rules_count": 0
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.0020016",
  "error_msg": "实例状态错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
