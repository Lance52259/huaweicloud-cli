# ListCustomerIps

This API is used to view the custom IPS rule list.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ips/custom-rule`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    0 - 1024
    **Default Value**
    N/A
  --action_type
    optional    integer    query    **Definition**
    Action of a custom IPS rule. This parameter is required only if a custom IPS rule is updated.
    **Constraints**
      N/A
    **Range**
    **0**: Only logs are recorded.
    **1**: Reset/Block
    **Default Value**
      N/A
  --affected_os
    optional    integer    query    **Definition**
    Affected OS.
    **Constraints**
    N/A
    **Range**
    **0**: any
    **1**: Windows
    **2**: Linux
    **3**: FreeBSD
    **4**: Solaris
    **5**: other Unix
    **6**: network device
    **7**: Mac OS
    **8**: ios
    **9**: android
    **10**: others
    **Default Value**
    N/A
  --attack_type
    optional    integer    query    **Definition**
    Attack type.
    **Constraints**
    N/A
    **Range**
    **1**: access control
    **2**: vulnerability scan
    **3**: email attack
    **4**: vulnerability exploit
    **5**: web attack
    **6**: password attack
    **7**: hijacking
    **8**: protocol exception
    **9**: Trojan
    **10**: worm
    **11**: buffer overflow
    **12**: hacker tool
    **13**: spyware
    **14**: DDoS flooding
    **15**: application-layer DDoS attack
    **16**: other suspicious behavior
    **17**: suspicious DNS activity
    **18**: phishing
    **19**: spam
    **20**: other attack
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is the ID of a project planned based on organizations. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml). If the enterprise project function is not enabled, the value is **0**.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --ips_id
    optional    string    query    **Definition**
    IPS rule ID, which can be obtained by calling the API for obtaining the IPS rule list. The ID is the value of **data.records.ips_id**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --ips_name
    optional    string    query    **Definition**
    IPS rule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --object_id
    optional    string    query    **Definition**
    Protected object ID. This field has been deprecated.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --protocol
    optional    integer    query    **Definition**
    Protocol type.
    **Constraints**
    N/A
    **Range**
    **1**: FTP
    **2**: TELNET
    **3**: SMTP
    **4**: DNS_TCP
    **5**: DNS_UDP
    **6**: DHCP
    **7**: TFTP
    **8**: FINGER
    **9**: HTTP
    **10**: POP3
    **11**: SUNRPC_TCP
    **12**: SUNRPC_UDP
    **13**: NNTP
    **14**: MSRPC_TCP
    **15**: MSRPC_UDP
    **16**: NETBIOS_NAME_TCP
    **17**: NETBIOS_NAME_UDP
    **18**: NETBIOS_SMB
    **19**: NETBIOS_DATAGRAM
    **20**: IMAP4
    **21**: SNMP
    **22**: LDAP
    **23**: MSSQL
    **24**: ORACLE
    **Default Value**
    N/A
  --severity
    optional    integer    query    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    **0**: critical
    **1**: high-risk
    **2**: medium-risk
    **3**: low-risk
    **Default Value**
    N/A
  --software
    optional    integer    query    **Definition**
    Affected software.
    **Constraints**
    N/A
    **Range**
    **0**: ANY
    **1**: ADOBE
    **2**: APACHE
    **3**: APPLE
    **4**: CA
    **5**: CISCO
    **6**: GOOGLE_CHROME
    **7**: HP
    **8**: IBM
    **9**: IE
    **10**: IIS
    **11**: MC_AFEE
    **12**: MEDIA_PLAYER
    **13**: MICROSOFT_NET
    **14**: MICROSOFT_EDGE
    **15**: MICROSOFT_EXCHANGE
    **16**: MICROSOFT_OFFICE
    **17**: MICROSOFT_OUTLOOK
    **18**: MICROSOFT_SHARE_POINT
    **19**: MICROSOFT_WINDOWS
    **20**: MOZILLA
    **21**: MSSQL
    **22**: MYSQL
    **23**: NOVELL
    **24**: ORACLE
    **25**: SAMBA
    **26**: SAMSUNG
    **27**: SAP
    **28**: SCADA
    **29**: SQUID
    **30**: SUN
    **31**: SYMANTEC
    **32**: TREND_MICRO
    **33**: VMWARE
    **34**: WORD_PRESS
    **35**: Others  
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListCustomerIps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListCustomerIps --skeleton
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListCustomerIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
      N/A
    **Range**
    1-1024
    **Default Value**
      N/A
  data.offset
    integer    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
      N/A
    **Range**
    0 - 1024
    **Default Value**
      N/A
  data.records.[N].action
    integer    **Definition**
    Action of a custom IPS rule. This parameter is required only if a custom IPS rule is updated.
    **Constraints**
      N/A
    **Range**
    **0**: Only logs are recorded.
    **1**: Reset/Block
    **Default Value**
      N/A
  data.records.[N].affected_os
    integer    **Definition**
    Affected OS.
    **Constraints**
      N/A
    **Range**
    **0**: any
    **1**: Windows
    **2**: Linux
    **3**: FreeBSD
    **4**: Solaris
    **5**: other Unix
    **6**: network device
    **7**: Mac OS
    **8**: ios
    **9**: android
    **10**: others    
    **Default Value**
      N/A
  data.records.[N].attack_type
    integer    **Definition**
    Attack type.
    **Constraints**
    N/A
    **Range**
    **1**: access control
    **2**: vulnerability scan
    **3**: email attack
    **4**: vulnerability exploit
    **5**: web attack
    **6**: password attack
    **7**: hijacking
    **8**: protocol exception
    **9**: Trojan
    **10**: worm
    **11**: buffer overflow
    **12**: hacker tool
    **13**: spyware
    **14**: DDoS flooding
    **15**: application-layer DDoS attack
    **16**: other suspicious behavior
    **17**: suspicious DNS activity
    **18**: phishing
    **19**: spam
    **20**: other attack
    **Default Value**
    N/A
  data.records.[N].config_status
    integer    **Definition**
    Rule configuration status.
    **Constraints**
      N/A
    **Range**
    **0**: initialized
    **1**: configuring
    **2**: configuration successful
    **3**: configuration failed
    **Default Value**
      N/A
  data.records.[N].content
    string    **Definition**
    Content that matches an IPS attack.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.records.[N].dst_port_type
    integer    **Definition**
    Port operation type.
    **Constraints**
      N/A
    **Range**
    **-1**: any
    **0**: include
    **1**: exclude
    **Default Value**
      N/A
  data.records.[N].dst_ports
    string    **Definition**
    Port.
    **Constraints**
      N/A
    **Range**
    1 - 65535
    **Default Value**
      N/A
  data.records.[N].ips_cfw_id
    string    **Definition**
    ID of a custom IPS rule in CFW.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.records.[N].ips_id
    string    **Definition**
    IPS rule ID, which can be obtained by calling the API for obtaining the IPS rule list. The ID is the value of **data.records.ips_id**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.records.[N].ips_name
    string    **Definition**
    IPS rule name.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.records.[N].protocol
    integer    **Definition**
    Protocol type.
    **Constraints**
      N/A
    **Range**
      **1**: FTP
      **2**: TELNET
      **3**: SMTP
      **4**: DNS_TCP
      **5**: DNS_UDP
      **6**: DHCP
      **7**: TFTP
      **8**: FINGER
      **9**: HTTP
      **10**: POP3
      **11**: SUNRPC_TCP
      **12**: SUNRPC_UDP
      **13**: NNTP
      **14**: MSRPC_TCP
      **15**: MSRPC_UDP
      **16**: NETBIOS_NAME_TCP
      **17**: NETBIOS_NAME_UDP
      **18**: NETBIOS_SMB
      **19**: NETBIOS_DATAGRAM
      **20**: IMAP4
      **21**: SNMP
      **22**: LDAP
      **23**: MSSQL
      **24**: ORACLE
      **Default Value**
      N/A
  data.records.[N].severity
    integer    **Definition**
    Severity.
    **Constraints**
    N/A
    **Range**
    **0**: critical
    **1**: high-risk
    **2**: medium-risk
    **3**: low-risk
    **Default Value**
    N/A
  data.records.[N].software
    integer    **Definition**
    Affected software.
    **Constraints**
      N/A
    **Range**
    **0**: ANY
    **1**: ADOBE
    **2**: APACHE
    **3**: APPLE
    **4**: CA
    **5**: CISCO
    **6**: GOOGLE_CHROME
    **7**: HP
    **8**: IBM
    **9**: IE
    **10**: IIS
    **11**: MC_AFEE
    **12**: MEDIA_PLAYER
    **13**: MICROSOFT_NET
    **14**: MICROSOFT_EDGE
    **15**: MICROSOFT_EXCHANGE
    **16**: MICROSOFT_OFFICE
    **17**: MICROSOFT_OUTLOOK
    **18**: MICROSOFT_SHARE_POINT
    **19**: MICROSOFT_WINDOWS
    **20**: MOZILLA
    **21**: MSSQL
    **22**: MYSQL
    **23**: NOVELL
    **24**: ORACLE
    **25**: SAMBA
    **26**: SAMSUNG
    **27**: SAP
    **28**: SCADA
    **29**: SQUID
    **30**: SUN
    **31**: SYMANTEC
    **32**: TREND_MICRO
    **33**: VMWARE
    **34**: WORD_PRESS
    **35**: Others
    **Default Value**
      N/A
  data.records.[N].src_port_type
    integer    **Definition**
    Port operation type.
    **Constraints**
      N/A
    **Range**
    **-1**: any
    **0**: include
    **1**: exclude
    **Default Value**
      N/A
  data.records.[N].src_ports
    string    **Definition**
    Port.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.records.[N].group_id
    string    **Definition**
    Cluster ID.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.total
    integer    **Definition**
    Number of custom IPS rules.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
```

## Output Examples

### Successful response example (HTTP 200)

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
        "ips_name": "Custom IPS.",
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
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
