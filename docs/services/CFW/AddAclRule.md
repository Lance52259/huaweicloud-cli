# AddAclRule

创建ACL规则

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/acl-rule`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --object_id
    required    string    body    **参数解释**：
    防护对象ID，是创建云防火墙后用于区分互联网边界防护和VPC边界防护的标志ID，可通过调用[查询防火墙实例接口](ListFirewallDetail.xml)获得，通过返回值中的data.records.protect_objects.object_id（.表示各对象之间层级的区分）获得
    **约束限制**：
    type为0时，object_id为互联网边界防护对象ID，type为1时，object_id为VPC边界防护对象ID，type可通过data.records.protect_objects.type（.表示各对象之间层级的区分）获得
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
  --rules.[N].action_type
    required    integer    body    **参数解释**：
    规则动作类型，用于区分规则对流量的动作
    **约束限制**：
    仅能使用数字0和1
    **取值范围**：
    0表示允许通行（permit），1表示拒绝通行（deny）
    **默认取值**：
    不涉及
  --rules.[N].address_type
    required    integer    body    **参数解释**：
    IP地址的互联网协议类型，用于指定IP地址的互联网协议，由客户指定
    **约束限制**：
    不涉及
    **取值范围**：
    0表示IPv4，1表示IPv6
    **默认取值**：
    不涉及
  --rules.[N].destination.type
    required    integer    body    **参数解释**：
    源或目的地址的输入类型，用于区分不同的输入类型
    **约束限制**：
    当规则type=0（互联网规则）或者type= 2（NAT规则）时方向值（direction）必填
    **取值范围**：
    0手动输入，1关联IP地址组，2域名，3地理位置，4域名组-应用型，5多对象，6域名组-网络型，7域名-应用型。
    **默认取值**：
    不涉及
  --rules.[N].long_connect_enable
    required    integer    body    **参数解释**：
    用于表示是否支持长连接。
    **约束限制**：
    不涉及
    **取值范围**：
    0表示不支持，1表示支持
    **默认取值**：
    不涉及
  --rules.[N].name
    required    string    body    **参数解释**：
    规则名称，由用户定义，用于标识规则
    **约束限制**：
    字符串长度为0到255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.type
    required    integer    body    **参数解释**：
    服务输入类型，用于明确规则的服务输入类型。
    **约束限制**：
    不涉及
    **取值范围**：
    0为手动输入类型，1为自动输入类型
    **默认取值**：
    不涉及
  --rules.[N].source.type
    required    integer    body    **参数解释**：
    源或目的地址的输入类型，用于区分不同的输入类型
    **约束限制**：
    当规则type=0（互联网规则）或者type= 2（NAT规则）时方向值（direction）必填
    **取值范围**：
    0手动输入，1关联IP地址组，2域名，3地理位置，4域名组-应用型，5多对象，6域名组-网络型，7域名-应用型。
    **默认取值**：
    不涉及
  --rules.[N].status
    required    integer    body    **参数解释**：
    规则启用状态，用于区分规则是否启用
    **约束限制**：
    仅能使用数字0和1
    **取值范围**：
    0表示禁用，1表示启用
    **默认取值**：
    不涉及
  --type
    required    integer    body    **参数解释**：
    规则类型，用于区分不同防护对象设置规则类型。
    **约束限制**：
    不涉及
    **取值范围**：
    
    0：互联网边界规则，源（source）和目的（destination）地址需要为公网IP或域名；
    1：VPC间规则，源（source）和目的（destination）地址需要为私有ip；
    2：NAT规则，源（source）地址需要为私网IP，目的地址为公网IP或域名。
    **默认取值**：
    不涉及
  --rules.[N].applications.[N]
    optional    array<string>    body    **参数解释**：
    规则应用协议列表
    **约束限制**：
    不涉及
    **取值范围**：
    规则应用类型包括：“HTTP”，"HTTPS"，"TLS1"，“DNS”，“SSH”，“MYSQL”，“SMTP”，“RDP”，“RDPS”，“VNC”，“POP3”，“IMAP4”，“SMTPS”，“POP3S”，“FTPS”，“ANY”，“BGP”等。
    **默认取值**：
    不涉及
  --rules.[N].description
    optional    string    body    **参数解释**：
    规则描述，用于描述规则的用途。
    **约束限制**：
    不涉及
    **取值范围**：
    长度在0-255之间
    **默认取值**：
    不涉及
  --rules.[N].destination.address
    optional    string    body    **参数解释**：
    IP地址信息，用于明确规则IP地址
    **约束限制**：
    当type为0手动输入时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.address_group.[N]
    optional    array<string>    body    **参数解释**：
    地址组id列表，用于明确规则引用地址组id列表。地址组id可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为0自定义地址组。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.address_set_id
    optional    string    body    **参数解释**：
    关联IP地址组ID，用于明确规则IP地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当type为1关联IP地址组时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.address_set_name
    optional    string    body    **参数解释**：
    关联IP地址组名称，用于明确规则IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当type为1关联IP地址组时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.address_set_type
    optional    integer    body    **参数解释**：
    地址组类型，用于明确规则引用地址组类型。
    **约束限制**：
    当address的type为1（关联IP地址组）时，此处不能为空。
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  --rules.[N].destination.address_type
    optional    integer    body    **参数解释**：
    IP地址互联网协议类型，用于区分不同互联网协议
    **约束限制**：
    当type为0手动输入时，此处不能为空
    **取值范围**：
    地址类型0 IPv4，1 IPv6。
    **默认取值**：
    不涉及
  --rules.[N].destination.domain_address_name
    optional    string    body    **参数解释**：
    域名名称或引用域名组名称，用于明确规则引用域名或域名组名称
    **约束限制**：
    当type为2（域名）或7（域名组-应用型）时，此处不能为空，长度为0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.domain_set_id
    optional    string    body    **参数解释**：
    域名组ID，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    type为4（应用型域名组）或6（网络域名组）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.domain_set_name
    optional    string    body    **参数解释**：
    域名组名称，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    type为4（应用型域名组）或6（网络域名组）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.ip_address.[N]
    optional    array<string>    body    **参数解释**：
    IP地址列表，用于明确规则引用IP地址列表。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.predefined_group.[N]
    optional    array<string>    body    **参数解释**：
    预定义地址组ID列表，用于明确规则引用预定义地址组id列表。地址组ID可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为1预定义地址组。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  --rules.[N].destination.region_list.[N].description_cn
    optional    string    body    **参数解释**：
    区域中文描述，仅当区域为中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.region_list.[N].description_en
    optional    string    body    **参数解释**：
    区域英文描述，仅当区域为非中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.region_list.[N].region_id
    optional    string    body    **参数解释**：
    区域ID，用于明确规则引用地域，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].destination.region_list.[N].region_type
    optional    integer    body    **参数解释**：
    区域类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：国家
    - 1：省份
    - 2：大洲
    **默认取值**：
    不涉及
  --rules.[N].destination.region_list_json
    optional    string    body    **参数解释**：
    规则地域列表json值，用于明确规则引用地域名称列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].direction
    optional    integer    body    **参数解释**：
    规则方向，用于指定规则是从云上至云下，还是云下至云上
    **约束限制**：
    当规则type=0（互联网规则）或者type= 2（NAT规则）时方向值必填
    **取值范围**：
    0表示外到内（云下到云上），1表示内到外（云上到云下），
    **默认取值**：
    不涉及
  --rules.[N].long_connect_time
    optional    integer    body    **参数解释**：
    长连接时长（s），用于表示流量产生会话保持的最大时长。
    **约束限制**：
    仅能为数字
    **取值范围**：
    1-86400000。
    **默认取值**：
    不涉及
  --rules.[N].long_connect_time_hour
    optional    integer    body    **参数解释**：
    长连接时长对应小时数（h）。
    **约束限制**：
    仅能为数字
    **取值范围**：
    0-24000。
    **默认取值**：
    不涉及
  --rules.[N].long_connect_time_minute
    optional    integer    body    **参数解释**：
    长连接时长对应分钟数（min）。
    **约束限制**：
    仅能为数字
    **取值范围**：
    0-60。
    **默认取值**：
    不涉及
  --rules.[N].long_connect_time_second
    optional    integer    body    **参数解释**：
    长连接时长对应秒数（s）。
    **约束限制**：
    仅能为数字
    **取值范围**：
    0-60。
    **默认取值**：
    不涉及
  --rules.[N].sequence.bottom
    optional    integer    body    **参数解释**：
    规则是否置底，用于确认规则是否置底
    **约束限制**：
    不涉及
    **取值范围**：
    0代表非置底，1代表置底
    **默认取值**：
    不涉及
  --rules.[N].sequence.dest_rule_id
    optional    string    body    **参数解释**：
    目标规则ID，填写后添加的新规则置位于此规则之后，非置顶时不能为空，置顶时为空，目标规则ID可以通过[查询防护规则接口](ListAclRules.xml)获得，通过返回值中的data.records.rule_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    非置顶时目标规则需要存在
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].sequence.top
    optional    integer    body    **参数解释**：
    规则是否置顶，用于确认规则是否置顶
    **约束限制**：
    不涉及
    **取值范围**：
    0代表非置顶，1代表置顶
    **默认取值**：
    不涉及
  --rules.[N].service.custom_service.[N].description
    optional    string    body    **参数解释**：
    服务组成员描述信息
    **约束限制**：
    字符串长度0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.custom_service.[N].dest_port
    optional    string    body    **参数解释**：
    目的端口，会话接收方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.custom_service.[N].name
    optional    string    body    **参数解释**：
    服务（协议、源端口、目的端口）成员
    **约束限制**：
    字符串长度0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.custom_service.[N].protocol
    optional    integer    body    **参数解释**：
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
  --rules.[N].service.custom_service.[N].source_port
    optional    string    body    **参数解释**：
    源端口，会话发起方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.dest_port
    optional    string    body    **参数解释**：
    目的端口，会话接收方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.predefined_group.[N]
    optional    array<string>    body    **参数解释**：
    预定义服务组ID列表，用于明确规则引用预定义服务组。服务组ID可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    查询条件中query_service_set_type需要设置为1预定义服务组。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.protocol
    optional    integer    body    **参数解释**：
    服务协议类型，用于明确规则引用服务协议类型。
    **约束限制**：
    type为0（手动类型）时，此处不能为空。
    **取值范围**：
    协议类型：TCP为6，UDP为17，ICMP为1，ICMPv6为58，Any为-1
    **默认取值**：
    不涉及
  --rules.[N].service.protocols.[N]
    optional    array<integer>    body    **参数解释**：
    协议列表，用于明确规则引用协议列表。
    **约束限制**：
    type为0（手动类型）时，此处不能为空。
    **取值范围**：
    协议类型：TCP为6，UDP为17，ICMP为1，ICMPv6为58，Any为-1
    **默认取值**：
    不涉及
  --rules.[N].service.service_group.[N]
    optional    array<string>    body    **参数解释**：
    服务组ID列表，用于明确规则引用服务组。服务组ID可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    查询条件中query_service_set_type需要设置为0自定义服务组。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.service_group_names.[N].name
    optional    string    body    **参数解释**：
    服务（协议、源端口、目的端口）组的名称。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.service_group_names.[N].protocols.[N]
    optional    array<integer>    body    **参数解释**：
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
  --rules.[N].service.service_group_names.[N].service_set_type
    optional    integer    body    **参数解释**：
    服务（协议、源端口、目的端口）组的类型
    **约束限制**：
    不涉及
    **取值范围**：
    0表示自定义服务组，1表示预定义服务组
    **默认取值**：
    不涉及
  --rules.[N].service.service_group_names.[N].set_id
    optional    string    body    **参数解释**：
    服务组ID，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.service_set_id
    optional    string    body    **参数解释**：
    服务组ID，用于明确规则引用服务组，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当address的type为1（关联IP地址组）时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.service_set_name
    optional    string    body    **参数解释**：
    服务（协议、源端口、目的端口）组的名称，用于明确规则引用服务组，可通过[获取服务组列表接口](ListServiceSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当address的type为1（关联IP地址组）时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].service.service_set_type
    optional    integer    body    **参数解释**：
    服务组类型，用于明确规则引用服务组类型。
    **约束限制**：
    不涉及
    **取值范围**：
    0表示自定义服务组，1表示常用Web服务，2表示常用远程登录和PING，3表示常用数据库
    **默认取值**：
    不涉及
  --rules.[N].service.source_port
    optional    string    body    **参数解释**：
    源端口，会话发起方的端口。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.address
    optional    string    body    **参数解释**：
    IP地址信息，用于明确规则IP地址
    **约束限制**：
    当type为0手动输入时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.address_group.[N]
    optional    array<string>    body    **参数解释**：
    地址组id列表，用于明确规则引用地址组id列表。地址组id可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为0自定义地址组。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.address_set_id
    optional    string    body    **参数解释**：
    关联IP地址组ID，用于明确规则IP地址组id，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当type为1关联IP地址组时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.address_set_name
    optional    string    body    **参数解释**：
    关联IP地址组名称，用于明确规则IP地址组名称，可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    当type为1关联IP地址组时，此处不能为空
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.address_set_type
    optional    integer    body    **参数解释**：
    地址组类型，用于明确规则引用地址组类型。
    **约束限制**：
    当address的type为1（关联IP地址组）时，此处不能为空。
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  --rules.[N].source.address_type
    optional    integer    body    **参数解释**：
    IP地址互联网协议类型，用于区分不同互联网协议
    **约束限制**：
    当type为0手动输入时，此处不能为空
    **取值范围**：
    地址类型0 IPv4，1 IPv6。
    **默认取值**：
    不涉及
  --rules.[N].source.domain_address_name
    optional    string    body    **参数解释**：
    域名名称或引用域名组名称，用于明确规则引用域名或域名组名称
    **约束限制**：
    当type为2（域名）或7（域名组-应用型）时，此处不能为空，长度为0-255
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.domain_set_id
    optional    string    body    **参数解释**：
    域名组ID，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。
    **约束限制**：
    type为4（应用型域名组）或6（网络域名组）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.domain_set_name
    optional    string    body    **参数解释**：
    域名组名称，用于明确规则引用域名组。可通过[查询域名组列表接口](ListDomainSets.xml)查询获得，通过返回值中的data.records.name（.表示各对象之间层级的区分）获得。
    **约束限制**：
    type为4（应用型域名组）或6（网络域名组）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.ip_address.[N]
    optional    array<string>    body    **参数解释**：
    IP地址列表，用于明确规则引用IP地址列表。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.predefined_group.[N]
    optional    array<string>    body    **参数解释**：
    预定义地址组ID列表，用于明确规则引用预定义地址组id列表。地址组ID可通过[查询地址组列表接口](ListAddressSets.xml)查询获得，通过返回值中的data.records.set_id（.表示各对象之间层级的区分）获得。查询条件中query_address_set_type需要设置为1预定义地址组。
    **约束限制**：
    当type为5（多对象）时不能为空。
    **取值范围**：
    0表示自定义地址组，1表示WAF回源IP地址组，2表示DDoS回源IP地址组，3表示NAT64转换地址组
    **默认取值**：
    不涉及
  --rules.[N].source.region_list.[N].description_cn
    optional    string    body    **参数解释**：
    区域中文描述，仅当区域为中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.region_list.[N].description_en
    optional    string    body    **参数解释**：
    区域英文描述，仅当区域为非中国区域时使用，可通过[地域信息表](cfw_02_0031.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.region_list.[N].region_id
    optional    string    body    **参数解释**：
    区域ID，用于明确规则引用地域，可通过[获取账号、IAM用户、项目、用户组、区域、委托的名称和ID](cfw_02_0030.xml)获取。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].source.region_list.[N].region_type
    optional    integer    body    **参数解释**：
    区域类型
    **约束限制**：
    不涉及
    **取值范围**：
    - 0：国家
    - 1：省份
    - 2：大洲
    **默认取值**：
    不涉及
  --rules.[N].source.region_list_json
    optional    string    body    **参数解释**：
    规则地域列表json值，用于明确规则引用地域名称列表
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].tag.tag_id
    optional    string    body    **参数解释**：
    规则标签ID
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].tag.tag_key
    optional    string    body    **参数解释**：
    规则标签键
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --rules.[N].tag.tag_value
    optional    string    body    **参数解释**：
    规则标签值
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW AddAclRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW AddAclRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "object_id": "value",
    "rules": [
      {
        "action_type": 1,
        "address_type": 1,
        "applications": [
          {}
        ],
        "description": "value",
        "destination": {
          "address": "value",
          "address_group": [
            {}
          ],
          "address_set_id": "value",
          "address_set_name": "value",
          "address_set_type": 1,
          "address_type": 1,
          "domain_address_name": "value",
          "domain_set_id": "value",
          "domain_set_name": "value",
          "ip_address": [
            {}
          ],
          "predefined_group": [
            {}
          ],
          "region_list": [
            {
              "description_cn": "value",
              "description_en": "value",
              "region_id": "value",
              "region_type": 1
            }
          ],
          "region_list_json": "value",
          "type": 1
        },
        "direction": 1,
        "long_connect_enable": 1,
        "long_connect_time": 1,
        "long_connect_time_hour": 1,
        "long_connect_time_minute": 1,
        "long_connect_time_second": 1,
        "name": "value",
        "sequence": {
          "bottom": 1,
          "dest_rule_id": "value",
          "top": 1
        },
        "service": {
          "custom_service": [
            {
              "description": "value",
              "dest_port": "value",
              "name": "value",
              "protocol": 1,
              "source_port": "value"
            }
          ],
          "dest_port": "value",
          "predefined_group": [
            {}
          ],
          "protocol": 1,
          "protocols": [
            {}
          ],
          "service_group": [
            {}
          ],
          "service_group_names": [
            {
              "name": "value",
              "protocols": [
                {}
              ],
              "service_set_type": 1,
              "set_id": "value"
            }
          ],
          "service_set_id": "value",
          "service_set_name": "value",
          "service_set_type": 1,
          "source_port": "value",
          "type": 1
        },
        "source": {
          "address": "value",
          "address_group": [
            {}
          ],
          "address_set_id": "value",
          "address_set_name": "value",
          "address_set_type": 1,
          "address_type": 1,
          "domain_address_name": "value",
          "domain_set_id": "value",
          "domain_set_name": "value",
          "ip_address": [
            {}
          ],
          "predefined_group": [
            {}
          ],
          "region_list": [
            {
              "description_cn": "value",
              "description_en": "value",
              "region_id": "value",
              "region_type": 1
            }
          ],
          "region_list_json": "value",
          "type": 1
        },
        "status": 1,
        "tag": {
          "tag_id": "value",
          "tag_key": "value",
          "tag_value": "value"
        }
      }
    ],
    "type": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW AddAclRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.rules.[N].id
    string    **参数解释**：
    规则ID
    **取值范围**：
    不涉及
  data.rules.[N].name
    string    **参数解释**：
    规则名称
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "rules": [
      {
        "id": "0475c516-0e41-4caf-990b-0c504eebd73f",
        "name": "testName"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00900016",
  "error_msg": "导入任务进行中，请任务结束后再操作"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
