# AddAclRule

This API is used to create an ACL rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/acl-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
  --fw_instance_id
    optional    string    query    **Definition**:
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**:
    N/A
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --object_id
    required    string    body    **Definition**:
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a CFW is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to 0, **object_id** indicates the protected object ID of the Internet border. If **type** is set to **1**, **object_id** indicates the protected object ID of the VPC border. The value of **type** can be obtained from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --rules.[N].action_type
    required    integer    body    **Definition**:
    Rule action type, which is used to distinguish the action of a rule on traffic.
    **Constraints**:
    Only **0** and **1** are allowed.
    **Range**:
    **0**: permit; **1**: deny
    **Default Value**:
    N/A
  --rules.[N].address_type
    required    integer    body    **Definition**:
    Internet protocol type of an IP address, which is specified by the customer.
    **Constraints**:
    N/A
    **Range**:
    **0**: IPv4; **1**: IPv6
    **Default Value**:
    N/A
  --rules.[N].destination.type
    required    integer    body    **Definition**:
    Input type of the source or destination address
    **Constraints**:
    If **type** is set to **0** (Internet rule) or **2** (NAT rule), the **direction** is mandatory.
    **Range**:
    **0** (manual input), **1** (associated IP address group), **2** (domain name), **3** (geographical location), **4** (domain name group) **5** (multiple objects), **6** (domain name group - network), **7** (domain name group - application).
    **Default Value**:
    N/A
  --rules.[N].long_connect_enable
    required    integer    body    **Definition**:
    Specifies whether persistent connections are supported.
    **Constraints**:
    N/A
    **Range**:
    **0**: not supported; **1**: supported
    **Default Value**:
    N/A
  --rules.[N].name
    required    string    body    **Definition**:
    Rule name, which is defined by a user and is used to identify a rule.
    **Constraints**:
    The string lentgh can be 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.type
    required    integer    body    **Definition**:
    Service input type, which is used to specify the service input type of a rule.
    **Constraints**:
    N/A
    **Range**:
    **0**: manual input; **1**: automatic input
    **Default Value**:
    N/A
  --rules.[N].source.type
    required    integer    body    **Definition**:
    Input type of the source or destination address
    **Constraints**:
    If **type** is set to **0** (Internet rule) or **2** (NAT rule), the **direction** is mandatory.
    **Range**:
    **0** (manual input), **1** (associated IP address group), **2** (domain name), **3** (geographical location), **4** (domain name group) **5** (multiple objects), **6** (domain name group - network), **7** (domain name group - application).
    **Default Value**:
    N/A
  --rules.[N].status
    required    integer    body    **Definition**:
    Rule status, which is used to determine whether a rule is enabled.
    **Constraints**:
    Only **0** and **1** are allowed.
    **Range**:
    **0**: disable; **1**: enable
    **Default Value**:
    N/A
  --type
    required    integer    body    **Definition**:
    Rule type, which is used to distinguish different protected objects.
    **Constraints**:
    N/A
    **Range**:
    **0**: Internet border rule. The source and destination addresses must be EIPs or domain names.
    **1**: Inter-VPC rule. The source and destination addresses must be private IP addresses.
    **2**: NAT rule. The source address must be a private IP address, and the destination address must be an EIP or a domain name.
    **Default Value**:
    N/A
  --rules.[N].applications.[N]
    optional    array<string>    body    **Definition**:
    List of protocols that a rule applies to.
    **Constraints**:
    N/A
    **Range**:
    Rule application type. Its value can be **HTTP**, **HTTPS**, **TLS1**, **DNS**, **SSH**, **MYSQL**, **SMTP**, **RDP**, **RDPS**, **VNC**, **POP3**, **IMAP4**, **SMTPS**, **POP3S**, **FTPS**, **ANY**, or **BGP**.
    **Default Value**:
    N/A
  --rules.[N].description
    optional    string    body    **Definition**:
    Rule description, which is used to describe the usage of a rule.
    **Constraints**:
    N/A
    **Range**:
    Can contain 0 to 255 characters.
    **Default Value**:
    N/A
  --rules.[N].destination.address
    optional    string    body    **Definition**:
    IP address information, which is used to specify the IP address of the rule.
    **Constraints**:
    If **type** is set to **0** (manual input), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.address_group.[N]
    optional    array<string>    body    **Definition**:
    Address group ID list, which is used to specify the list of address group IDs referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **0** (user-defined address group).
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.address_set_id
    optional    string    body    **Definition**:
    ID of the associated IP address group. You can query the IP address group ID by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.address_set_name
    optional    string    body    **Definition**:
    Name of the associated IP address group. You can query the IP address group name by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.address_set_type
    optional    integer    body    **Definition**:
    Address group type, which is used to specify the address group type referenced by a rule.
    **Constraints**:
    If **address** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    **0** (user-defined address group), **1** (WAF proxy IP address group), or **3** (NAT64 address group).
    **Default Value**:
    N/A
  --rules.[N].destination.address_type
    optional    integer    body    **Definition**:
    IP address protocol type, which is used to distinguish different Internet protocols.
    **Constraints**:
    If **type** is set to **0** (manual input), this parameter cannot be left blank.
    **Range**:
    Address type: **0** (IPv4); **1**: (IPv6)
    **Default Value**:
    N/A
  --rules.[N].destination.domain_address_name
    optional    string    body    **Definition**:
    Domain name or domain name group name, which is used to specify the domain name or domain name group name referenced by the rule.
    **Constraints**:
    The value cannot be left blank when **type** is set to **2** (domain name) or **7** (domain name group - application). The value can contain up to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.domain_set_id
    optional    string    body    **Definition**:
    Domain group ID, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    The value cannot be left blank when **type** is set to **4** (domain name group) or **7** (domain name group - application).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.domain_set_name
    optional    string    body    **Definition**:
    Domain group name, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    The value cannot be left blank when **type** is set to **4** (domain name group) or **7** (domain name group - application).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.ip_address.[N]
    optional    array<string>    body    **Definition**:
    IP address list, which is used to specify the IP address list referenced by a rule.
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.predefined_group.[N]
    optional    array<string>    body    **Definition**:
    ID list of predefined address groups. It is used to specify the predefined address group ID list referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **1** (predefined address group).
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    It value can be **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
    **Default Value**:
    N/A
  --rules.[N].destination.region_list.[N].description_cn
    optional    string    body    **Definition**:
    Region description in Chinese, which is used only for China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.region_list.[N].description_en
    optional    string    body    **Definition**:
    Region description in English, which is used only for non-China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.region_list.[N].region_id
    optional    string    body    **Definition**:
    Region ID, which is used to specify the region where a rule is used. You can obtain the region ID by referring to [Obtaining the Names and IDs of an Account, IAM User, Project, User Group, Region, and Agency](cfw_02_0030.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].destination.region_list.[N].region_type
    optional    integer    body    **Definition**:
    Area type
    **Constraints**:
    N/A
    **Range**:
    **0**: country; **1**: province; **2**: continent
    **Default Value**:
    N/A
  --rules.[N].destination.region_list_json
    optional    string    body    **Definition**:
    JSON value of the rule region list, which is used to specify the region name list referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].direction
    optional    integer    body    **Definition**:
    Rule direction. It can be from the cloud to on-premises, or from on-premises to the cloud.
    **Constraints**:
    If **type** is set to **0** (Internet rule) or **2** (NAT rule), the **direction** is mandatory.
    **Range**:
    **0**: inbound (on-premises to cloud); **1**: outbound (cloud to on-premises).
    **Default Value**:
    N/A
  --rules.[N].long_connect_time
    optional    integer    body    **Definition**:
    Duration (in seconds) of a persistent connection, that is, the maximum duration of a traffic session.
    **Constraints**:
    Only numbers are allowed.
    **Range**:
    1-86,400,000.
    **Default Value**:
    N/A
  --rules.[N].long_connect_time_hour
    optional    integer    body    **Definition**:
    Persistent connection duration (in hours).
    **Constraints**:
    Only numbers are allowed.
    **Range**:
    0-24,000.
    **Default Value**:
    N/A
  --rules.[N].long_connect_time_minute
    optional    integer    body    **Definition**:
    Persistent connection duration (in minutes).
    **Constraints**:
    Only numbers are allowed.
    **Range**:
    0–60
    **Default Value**:
    N/A
  --rules.[N].long_connect_time_second
    optional    integer    body    **Definition**:
    Persistent connection duration (in seconds).
    **Constraints**:
    Only numbers are allowed.
    **Range**:
    0–60
    **Default Value**:
    N/A
  --rules.[N].sequence.bottom
    optional    integer    body    **Definition**:
    Whether a rule is pinned at the bottom.
    **Constraints**:
    N/A
    **Range**:
    **0**: not pinned; **1**: pinned
    **Default Value**:
    N/A
  --rules.[N].sequence.dest_rule_id
    optional    string    body    **Definition**:
    ID of the target rule. After it is configured, the added rules will be placed after this rule. This parameter cannot be left blank when the added rule is not pinned on top, and can be left blank when the added rule is pinned on top. The rule ID can be obtained by calling the [API for querying protection rules](ListAclRules.xml). Find the value in **data.records.rule_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If the added rule is not pinned on top, the rule ID specified here must be valid.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].sequence.top
    optional    integer    body    **Definition**:
    Whether a rule is pinned on top.
    **Constraints**:
    N/A
    **Range**:
    **0**: not pinned; **1**: pinned
    **Default Value**:
    N/A
  --rules.[N].service.custom_service.[N].description
    optional    string    body    **Definition**:
    Service (protocol, source port, or destination port) member.
    **Constraints**:
    The value must be a string consisting of 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.custom_service.[N].dest_port
    optional    string    body    **Definition**:
    Destination port, that is, the port of the session receiver.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.custom_service.[N].name
    optional    string    body    **Definition**:
    Service (protocol, source port, or destination port) member.
    **Constraints**:
    The value must be a string consisting of 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.custom_service.[N].protocol
    optional    integer    body    **Definition**:
    Protocol type, which is used to specify the network protocol of a rule.
    **Constraints**:
    If **RuleServiceDto.type** is set to **0**, this parameter cannot be left blank.
    **Range**:
    **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  --rules.[N].service.custom_service.[N].source_port
    optional    string    body    **Definition**:
    Source port, that is, the port of the session initiator.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.dest_port
    optional    string    body    **Definition**:
    Destination port, that is, the port of the session receiver.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.predefined_group.[N]
    optional    array<string>    body    **Definition**:
    ID list of predefined service groups, which is used to specify predefined service groups referenced by a rule. Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    In the search criteria, **query_service_set_type** must be set to **1** (predefined service group).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.protocol
    optional    integer    body    **Definition**:
    Service protocol type, which is used to specify the service protocol type referenced by a rule.
    **Constraints**:
    If **type** is set to **0** (manual), this parameter cannot be left blank.
    **Range**:
    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  --rules.[N].service.protocols.[N]
    optional    array<integer>    body    **Definition**:
    Protocol list, which is used to specify the protocol list referenced by a rule.
    **Constraints**:
    If **type** is set to **0** (manual), this parameter cannot be left blank.
    **Range**:
    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  --rules.[N].service.service_group.[N]
    optional    array<string>    body    **Definition**:
    Service group ID list, which is used to specify the service groups referenced by a rule. Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    In the search criteria, **query_service_set_type** must be set to **0** (user-defined service group).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.service_group_names.[N].name
    optional    string    body    **Definition**:
    Name of a service (protocol, source port, or destination port) group.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.service_group_names.[N].protocols.[N]
    optional    array<integer>    body    **Definition**:
    Protocol List
    **Constraints**:
    N/A
    **Range**:
    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  --rules.[N].service.service_group_names.[N].service_set_type
    optional    integer    body    **Definition**:
    Type of a service (protocol, source port, or destination port) group.
    **Constraints**:
    N/A
    **Range**:
    **0**: custom service group; **1**: predefined service group
    **Default Value**:
    N/A
  --rules.[N].service.service_group_names.[N].set_id
    optional    string    body    **Definition**:
    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.service_set_id
    optional    string    body    **Definition**:
    Service group ID, which specifies the service group referenced by a rule. The service group ID can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **address** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.service_set_name
    optional    string    body    **Definition**:
    Name of a service (protocol, source port, or destination port) group. It specifies the service group referenced by a rule. It can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **address** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].service.service_set_type
    optional    integer    body    **Definition**:
    Service group type, which is used to specify the service group type referenced by a rule.
    **Constraints**:
    N/A
    **Range**:
    **0** (user-defined service group), **1** (common web service), **2** (common remote login and ping), or **3** (common database).
    **Default Value**:
    N/A
  --rules.[N].service.source_port
    optional    string    body    **Definition**:
    Source port, that is, the port of the session initiator.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.address
    optional    string    body    **Definition**:
    IP address information, which is used to specify the IP address of the rule.
    **Constraints**:
    If **type** is set to **0** (manual input), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.address_group.[N]
    optional    array<string>    body    **Definition**:
    Address group ID list, which is used to specify the list of address group IDs referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **0** (user-defined address group).
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.address_set_id
    optional    string    body    **Definition**:
    ID of the associated IP address group. You can query the IP address group ID by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.address_set_name
    optional    string    body    **Definition**:
    Name of the associated IP address group. You can query the IP address group name by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.address_set_type
    optional    integer    body    **Definition**:
    Address group type, which is used to specify the address group type referenced by a rule.
    **Constraints**:
    If **address** is set to **1** (associated IP address group), this parameter cannot be left blank.
    **Range**:
    **0** (user-defined address group), **1** (WAF proxy IP address group), or **3** (NAT64 address group).
    **Default Value**:
    N/A
  --rules.[N].source.address_type
    optional    integer    body    **Definition**:
    IP address protocol type, which is used to distinguish different Internet protocols.
    **Constraints**:
    If **type** is set to **0** (manual input), this parameter cannot be left blank.
    **Range**:
    Address type: **0** (IPv4); **1**: (IPv6)
    **Default Value**:
    N/A
  --rules.[N].source.domain_address_name
    optional    string    body    **Definition**:
    Domain name or domain name group name, which is used to specify the domain name or domain name group name referenced by the rule.
    **Constraints**:
    The value cannot be left blank when **type** is set to **2** (domain name) or **7** (domain name group - application). The value can contain up to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.domain_set_id
    optional    string    body    **Definition**:
    Domain group ID, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    The value cannot be left blank when **type** is set to **4** (domain name group) or **7** (domain name group - application).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.domain_set_name
    optional    string    body    **Definition**:
    Domain group name, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    The value cannot be left blank when **type** is set to **4** (domain name group) or **7** (domain name group - application).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.ip_address.[N]
    optional    array<string>    body    **Definition**:
    IP address list, which is used to specify the IP address list referenced by a rule.
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.predefined_group.[N]
    optional    array<string>    body    **Definition**:
    ID list of predefined address groups. It is used to specify the predefined address group ID list referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **1** (predefined address group).
    **Constraints**:
    This parameter cannot be left blank when **type** is set to **5** (multiple objects).
    **Range**:
    It value can be **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
    **Default Value**:
    N/A
  --rules.[N].source.region_list.[N].description_cn
    optional    string    body    **Definition**:
    Region description in Chinese, which is used only for China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.region_list.[N].description_en
    optional    string    body    **Definition**:
    Region description in English, which is used only for non-China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.region_list.[N].region_id
    optional    string    body    **Definition**:
    Region ID, which is used to specify the region where a rule is used. You can obtain the region ID by referring to [Obtaining the Names and IDs of an Account, IAM User, Project, User Group, Region, and Agency](cfw_02_0030.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].source.region_list.[N].region_type
    optional    integer    body    **Definition**:
    Area type
    **Constraints**:
    N/A
    **Range**:
    **0**: country; **1**: province; **2**: continent
    **Default Value**:
    N/A
  --rules.[N].source.region_list_json
    optional    string    body    **Definition**:
    JSON value of the rule region list, which is used to specify the region name list referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].tag.tag_id
    optional    string    body    **Definition**:
    Rule ID
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].tag.tag_key
    optional    string    body    **Definition**:
    Rule tag key.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --rules.[N].tag.tag_value
    optional    string    body    **Definition**:
    Rule tag value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW AddAclRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW AddAclRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "object_id": "string",
    "rules": [
      {
        "action_type": 0,
        "address_type": 0,
        "applications": [
          {}
        ],
        "description": "string",
        "destination": {
          "address": "string",
          "address_group": [
            {}
          ],
          "address_set_id": "string",
          "address_set_name": "string",
          "address_set_type": 0,
          "address_type": 0,
          "domain_address_name": "string",
          "domain_set_id": "string",
          "domain_set_name": "string",
          "ip_address": [
            {}
          ],
          "predefined_group": [
            {}
          ],
          "region_list": [
            {
              "description_cn": "string",
              "description_en": "string",
              "region_id": "string",
              "region_type": 0
            }
          ],
          "region_list_json": "string",
          "type": 0
        },
        "direction": 0,
        "long_connect_enable": 0,
        "long_connect_time": 0,
        "long_connect_time_hour": 0,
        "long_connect_time_minute": 0,
        "long_connect_time_second": 0,
        "name": "string",
        "sequence": {
          "bottom": 0,
          "dest_rule_id": "string",
          "top": 0
        },
        "service": {
          "custom_service": [
            {
              "description": "string",
              "dest_port": "string",
              "name": "string",
              "protocol": 0,
              "source_port": "string"
            }
          ],
          "dest_port": "string",
          "predefined_group": [
            {}
          ],
          "protocol": 0,
          "protocols": [
            {}
          ],
          "service_group": [
            {}
          ],
          "service_group_names": [
            {
              "name": "string",
              "protocols": [
                {}
              ],
              "service_set_type": 0,
              "set_id": "string"
            }
          ],
          "service_set_id": "string",
          "service_set_name": "string",
          "service_set_type": 0,
          "source_port": "string",
          "type": 0
        },
        "source": {
          "address": "string",
          "address_group": [
            {}
          ],
          "address_set_id": "string",
          "address_set_name": "string",
          "address_set_type": 0,
          "address_type": 0,
          "domain_address_name": "string",
          "domain_set_id": "string",
          "domain_set_name": "string",
          "ip_address": [
            {}
          ],
          "predefined_group": [
            {}
          ],
          "region_list": [
            {
              "description_cn": "string",
              "description_en": "string",
              "region_id": "string",
              "region_type": 0
            }
          ],
          "region_list_json": "string",
          "type": 0
        },
        "status": 0,
        "tag": {
          "tag_id": "string",
          "tag_key": "string",
          "tag_value": "string"
        }
      }
    ],
    "type": 0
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW AddAclRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.rules.[N].id
    string    **Definition**:
    Rule ID
    **Range**:
    N/A
  data.rules.[N].name
    string    **Definition**:
    Rule
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00900016",
  "error_msg": "Import is in progress. Please wait until it is complete."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
