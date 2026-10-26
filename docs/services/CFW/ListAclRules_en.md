# ListAclRules

This API is used to query a protection rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/acl-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    **Definition**:
    Number of records displayed on each page.
    **Constraints**:
    Must be digits
    **Range**:
    1-1024
    **Default Value**:
    N/A
  --object_id
    required    string    query    **Definition**:
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a CFW is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to 0, **object_id** indicates the protected object ID of the Internet border. If **type** is set to **1**, **object_id** indicates the protected object ID of the VPC border. The value of **type** can be obtained from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --offset
    required    integer    query    **Definition**:
    Offset, which specifies the start position of the record to be returned.
    **Constraints**:
    Must be digits
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    N/A
  --action_type
    optional    integer    query    **Definition**:
    Rule action type, which is used to distinguish the action of a rule on traffic.
    **Constraints**:
    Only **0** and **1** are allowed.
    **Range**:
    **0**: permit; **1**: deny
    **Default Value**:
    N/A
  --address_type
    optional    integer    query    **Definition**:
    Internet protocol type of an IP address, which is specified by the customer.
    **Constraints**:
    N/A
    **Range**:
    **0**: IPv4; **1**: IPv6
    **Default Value**:
    N/A
  --application
    optional    string    query    **Definition**:
    List of protocols that a rule applies to.
    **Constraints**:
    N/A
    **Range**:
    Rule application type. Its value can be **HTTP**, **HTTPS**, **TLS1**, **DNS**, **SSH**, **MYSQL**, **SMTP**, **RDP**, **RDPS**, **VNC**, **POP3**, **IMAP4**, **SMTPS**, **POP3S**, **FTPS**, **ANY**, or **BGP**.
    **Default Value**:
    N/A
  --destination
    optional    string    query    **Definition**:
    Destination address.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --direction
    optional    integer    query    **Definition**:
    Rule direction. It can be from the cloud to on-premises, or from on-premises to the cloud.
    **Constraints**:
    If **type** is set to **0** (Internet rule) or **2** (NAT rule), the direction is mandatory.
    **Range**:
    **0**: inbound (on-premises to cloud); **1**: outbound (cloud to on-premises).
    **Default Value**:
    N/A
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
  --ip
    optional    string    query    **Definition**:
    IP address information.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --name
    optional    string    query    **Definition**:
    Rule name, which is defined by a user and is used to identify a rule.
    **Constraints**:
    The string length can be 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  --service
    optional    string    query    **Definition**:
    Service Port
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --source
    optional    string    query    **Definition**:
    Source address.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --status
    optional    integer    query    **Definition**:
    Rule status, which is used to determine whether a rule is enabled.
    **Constraints**:
    Only **0** and **1** are allowed.
    **Range**:
    **0**: disable; **1**: enable
    **Default Value**:
    N/A
  --tags_id
    optional    string    query    **Definition**:
    Rule tag ID, which is generated when a rule is created.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --type
    optional    integer    query    **Definition**:
    Rule type, which is used to distinguish different protected objects.
    **Constraints**:
    N/A
    **Range**:
    **0**: Internet border rule. The source and destination addresses must be EIPs or domain names.
    **1**: Inter-VPC rule. The source and destination addresses must be private IP addresses.
    **2**: NAT rule. The source address must be a private IP address, and the destination address must be an EIP or a domain name.
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListAclRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListAclRules --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListAclRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.offset
    integer    **Definition**:
    Offset, which specifies the start position of the record to be returned.
    **Range**:
    Greater than or equal to 0
  data.limit
    integer    **Definition**:
    Number of records displayed on each page.
    **Range**:
    1-1024
  data.total
    integer    **Definition**:
    Query the total number of rules in the rule list.
    **Range**:
    Greater than 0
  data.object_id
    string    **Definition**:
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a cloud firewall is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). In the return value, find the ID in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects). If the value of **type** is **0**, **object_id** is the protected object ID on the Internet border. If the value of **type** is **1**, **object_id** is the protected object ID on the VPC border. You can obtain the value of **type** from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**:
    32-bit UUID
  data.up_rules_count
    integer    **Definition**:
    Number of rules on top.
    **Range**:
    N/A
  data.records.[N].rule_id
    string    **Definition**:
    Rule ID
    **Range**:
    N/A
  data.records.[N].order_id
    integer    **Definition**:
    Sorting ID.
    **Range**:
    N/A
  data.records.[N].applications.[N]
    array<string>    **Definition**:
    Application list.
    **Range**:
    N/A
  data.records.[N].address_type
    integer    **Definition**
    Internet protocol type of an IP address, which is specified by the customer.
    **Constraints**
    N/A
    **Range**
    **0**: IPv4
    **1**: IPv6
    **Default Value**
    N/A
  data.records.[N].name
    string    **Definition**:
    Rule
    **Range**:
    N/A
  data.records.[N].direction
    integer    **Definition**:
    Rule direction.
    **Range**:
    **0** (inbound), **1** (outbound)
  data.records.[N].action_type
    integer    **Definition**:
    Rule action type, which is used to distinguish the action of a rule on traffic.
    **Range**:
    **0**: permit; **1**: deny
  data.records.[N].status
    integer    **Definition**:
    Rule status, which is used to determine whether a rule is enabled.
    **Range**:
    **0**: disable; **1**: enable
  data.records.[N].description
    string    **Definition**:
    Rule description, which is used to describe the usage of a rule.
    **Range**:
    N/A
  data.records.[N].long_connect_time
    integer    **Definition**:
    Persistent connection duration (in seconds).
    **Range**:
    1-86,400,000.
  data.records.[N].long_connect_enable
    integer    **Definition**:
    Specifies whether persistent connections are supported.
    **Range**:
    The value 0 indicates that a feature is not supported, and the value 1 indicates that a feature is supported.
  data.records.[N].long_connect_time_hour
    integer    **Definition**:
    Persistent connection duration (in hours).
    **Range**:
    0-24,000.
  data.records.[N].long_connect_time_minute
    integer    **Definition**:
    Persistent connection duration (in minutes).
    **Range**:
    0–60
  data.records.[N].long_connect_time_second
    integer    **Definition**:
    Persistent connection duration (in seconds).
    **Range**:
    0–60
  data.records.[N].source.type
    integer    **Definition**:
    Address input type, which is used to distinguish different input types.
    **Constraints**:
    N/A
    **Range**:
    **0** (manual input), **1** (associated IP address group), **2** (domain name), **3** (geographical location), **4** (domain name group) **5** (multiple objects), **6** (domain name group - network), **7** (domain name group - application).
    **Default Value**:
    N/A
  data.records.[N].source.address_type
    integer    **Definition**:
    IP address protocol type, which is used to distinguish different Internet protocols.
    **Constraints**:
    N/A
    **Range**:
    Address type: **0** (IPv4); **1**: (IPv6)
    **Default Value**:
    N/A
  data.records.[N].source.address
    string    **Definition**:
    IP address information, which is used to specify the IP address of the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.address_set_id
    string    **Definition**:
    ID of the associated IP address group. You can query the IP address group ID by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.address_set_name
    string    **Definition**:
    Name of the associated IP address group. You can query the IP address group name by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.domain_address_name
    string    **Definition**:
    Domain name or domain name group name, which is used to specify the domain name or domain name group name referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.region_list_json
    string    **Definition**:
    JSON value of the rule region list, which is used to specify the region name list referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.region_list.[N].region_id
    string    **Definition**:
    Region ID, which is used to specify the region where a rule is used. You can obtain the region ID by referring to [Obtaining the Names and IDs of an Account, IAM User, Project, User Group, Region, and Agency](cfw_02_0030.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.region_list.[N].description_cn
    string    **Definition**:
    Region description in Chinese, which is used only for China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.region_list.[N].description_en
    string    **Definition**:
    Region description in English, which is used only for non-China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.region_list.[N].region_type
    integer    **Definition**:
    Area type
    **Constraints**:
    N/A
    **Range**:
    **0**: country; **1**: province; **2**: continent
    **Default Value**:
    N/A
  data.records.[N].source.domain_set_id
    string    **Definition**:
    Domain group ID, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.domain_set_name
    string    **Definition**:
    Domain group name, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.ip_address.[N]
    array<string>    **Definition**:
    IP address list, which is used to specify the IP address list referenced by a rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.address_group.[N]
    array<string>    **Definition**:
    Address group ID list, which is used to specify the list of address group IDs referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **0** (user-defined address group).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].source.address_group_names.[N].address_set_type
    integer    Address group type: **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
  data.records.[N].source.address_group_names.[N].name
    string    Name of an associated IP address group, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
  data.records.[N].source.address_group_names.[N].set_id
    string    ID of an associated IP address group, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  data.records.[N].source.address_set_type
    integer    **Definition**:
    Address group type, which is used to specify the address group type referenced by a rule.
    **Constraints**:
    N/A
    **Range**:
    **0** (user-defined address group), **1** (WAF proxy IP address group), or **3** (NAT64 address group)
    **Default Value**:
    N/A
  data.records.[N].destination.type
    integer    **Definition**:
    Address input type, which is used to distinguish different input types.
    **Constraints**:
    N/A
    **Range**:
    **0** (manual input), **1** (associated IP address group), **2** (domain name), **3** (geographical location), **4** (domain name group) **5** (multiple objects), **6** (domain name group - network), **7** (domain name group - application).
    **Default Value**:
    N/A
  data.records.[N].destination.address_type
    integer    **Definition**:
    IP address protocol type, which is used to distinguish different Internet protocols.
    **Constraints**:
    N/A
    **Range**:
    Address type: **0** (IPv4); **1**: (IPv6)
    **Default Value**:
    N/A
  data.records.[N].destination.address
    string    **Definition**:
    IP address information, which is used to specify the IP address of the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.address_set_id
    string    **Definition**:
    ID of the associated IP address group. You can query the IP address group ID by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.address_set_name
    string    **Definition**:
    Name of the associated IP address group. You can query the IP address group name by calling the [API for querying address groups](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.domain_address_name
    string    **Definition**:
    Domain name or domain name group name, which is used to specify the domain name or domain name group name referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.region_list_json
    string    **Definition**:
    JSON value of the rule region list, which is used to specify the region name list referenced by the rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.region_list.[N].region_id
    string    **Definition**:
    Region ID, which is used to specify the region where a rule is used. You can obtain the region ID by referring to [Obtaining the Names and IDs of an Account, IAM User, Project, User Group, Region, and Agency](cfw_02_0030.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.region_list.[N].description_cn
    string    **Definition**:
    Region description in Chinese, which is used only for China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.region_list.[N].description_en
    string    **Definition**:
    Region description in English, which is used only for non-China regions and can be obtained from the [region information table](cfw_02_0031.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.region_list.[N].region_type
    integer    **Definition**:
    Area type
    **Constraints**:
    N/A
    **Range**:
    **0**: country; **1**: province; **2**: continent
    **Default Value**:
    N/A
  data.records.[N].destination.domain_set_id
    string    **Definition**:
    Domain group ID, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.domain_set_name
    string    **Definition**:
    Domain group name, which is used to specify the domain name group referenced by a rule. Its value can be obtained by calling the [API for querying the domain name group list](ListDomainSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.ip_address.[N]
    array<string>    **Definition**:
    IP address list, which is used to specify the IP address list referenced by a rule.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.address_group.[N]
    array<string>    **Definition**:
    Address group ID list, which is used to specify the list of address group IDs referenced by a rule. Its value can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects). In the search criteria, **query_address_set_type** must be set to **0** (user-defined address group).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].destination.address_group_names.[N].address_set_type
    integer    Address group type: **0** (user-defined address group), **1** (WAF proxy IP address group), **2** (DDoS back-to-source IP address group), or **3** (NAT64 address group).
  data.records.[N].destination.address_group_names.[N].name
    string    Name of an associated IP address group, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.name** (The period [.] is used to separate different levels of objects).
  data.records.[N].destination.address_group_names.[N].set_id
    string    ID of an associated IP address group, which can be obtained by calling the [API for querying the address group list](ListAddressSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
  data.records.[N].destination.address_set_type
    integer    **Definition**:
    Address group type, which is used to specify the address group type referenced by a rule.
    **Constraints**:
    N/A
    **Range**:
    **0** (user-defined address group), **1** (WAF proxy IP address group), or **3** (NAT64 address group)
    **Default Value**:
    N/A
  data.records.[N].service.type
    integer    Service input type: **0** (manual), **1** (automatic).
  data.records.[N].service.protocol
    integer    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].service.protocols.[N]
    array<integer>    Protocol list. Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (any). It cannot be left blank when **type** is set to **0** (manual), and can be left blank when **type** is set to **1** (automatic).
  data.records.[N].service.source_port
    string    Source port.
  data.records.[N].service.dest_port
    string    Destination port.
  data.records.[N].service.service_set_id
    string    Service group ID.
  data.records.[N].service.service_set_name
    string    Service group name.
  data.records.[N].service.custom_service.[N].protocol
    integer    **Definition**:
    Protocol type, which is used to specify the network protocol of a rule.
    **Constraints**:
    If **RuleServiceDto.type** is set to **0**, this parameter cannot be left blank.
    **Range**:
    **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  data.records.[N].service.custom_service.[N].source_port
    string    **Definition**:
    Source port, that is, the port of the session initiator.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.custom_service.[N].dest_port
    string    **Definition**:
    Destination port, that is, the port of the session receiver.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.custom_service.[N].description
    string    **Definition**:
    Service (protocol, source port, or destination port) member.
    **Constraints**:
    The value must be a string consisting of 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.custom_service.[N].name
    string    **Definition**:
    Service (protocol, source port, or destination port) member.
    **Constraints**:
    The value must be a string consisting of 0 to 255 characters.
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.service_group.[N]
    array<string>    Service group ID list.
  data.records.[N].service.service_group_names.[N].name
    string    **Definition**:
    Name of a service (protocol, source port, or destination port) group.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.service_group_names.[N].protocols.[N]
    array<integer>    **Definition**:
    Protocol List
    **Constraints**:
    N/A
    **Range**:
    Protocol type: **6** (TCP), **17** (UDP), **1** (ICMP), **58** (ICMPv6), or **-1** (Any).
    **Default Value**:
    N/A
  data.records.[N].service.service_group_names.[N].service_set_type
    integer    **Definition**:
    Type of a service (protocol, source port, or destination port) group.
    **Constraints**:
    N/A
    **Range**:
    **0**: custom service group; **1**: predefined service group
    **Default Value**:
    N/A
  data.records.[N].service.service_group_names.[N].set_id
    string    **Definition**:
    Service group ID, which can be obtained by calling the [API for querying the service group list](ListServiceSets.xml). Find the value in **data.records.set_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].service.service_set_type
    integer    Service group type: **0** (user-defined service group), **1** (common web service), **2** (common remote login and ping), or **3** (common database).
  data.records.[N].type
    integer    **Definition**:
    Rule type, which is used to distinguish different protected objects.
    **Range**:
    **0**: Internet border rule. The source and destination addresses must be EIPs or domain names.
    **1**: Inter-VPC rule. The source and destination addresses must be private IP addresses.
    **2**: NAT rule. The source address must be a private IP address, and the destination address must be an EIP or a domain name.
  data.records.[N].created_date
    string    **Definition**:
    Specifies the time when the assignment was added.
    **Range**:
    N/A
  data.records.[N].modified_date
    string    **Definition**:
    Time when the rule was modified.
    **Range**:
    N/A
  data.records.[N].last_open_time
    string    **Definition**:
    Last time when the rule was enabled.
    **Range**:
    N/A
  data.records.[N].tag.tag_id
    string    **Definition**:
    Rule ID
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].tag.tag_key
    string    **Definition**:
    Rule tag key.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  data.records.[N].tag.tag_value
    string    **Definition**:
    Rule tag value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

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
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.0020016",
  "error_msg": "Incorrect instance status."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
