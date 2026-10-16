# ShowCustomerIpsInfo

Function: Query custom IPS rule details. Feature: Query custom IPS rule details based on the IPS ID entered in the path.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ips/custom-rule/{{ips_cfw_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ips_cfw_id
    required    string    path    **Definition**
    ID of a custom IPS rule in CFW.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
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
```

## Examples

```bash
hcloud CFW ShowCustomerIpsInfo --cli-profile=profileName --project_id=value --ips_cfw_id=value --fw_instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.action
    integer    **Definition**
    Action of a custom IPS rule. This parameter is required only if a custom IPS rule is updated.
    **Constraints**
      N/A
    **Range**
    **0**: Only logs are recorded.
    **1**: Reset/Block
    **Default Value**
      N/A
  data.group_id
    string    **Definition**
    Firewall cluster ID. This parameter has been discarded.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.affected_os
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
  data.attack_type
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
  data.config_status
    integer    **Definition**
    Rule status.
    **Constraints**
    N/A
    **Range**
    **0**: initialized
    **1**: configuring
    **2**: configuration successful
    **3**: configuration failed
    **Default Value**
      N/A
  data.contents.[N].content
    string    **Definition**
    Content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.contents.[N].depth
    integer    **Definition**
    End position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.contents.[N].is_hex
    boolean    **Definition**
    Whether the packet content is in hexadecimal format.
    **Constraints**
    N/A
    **Range**
    **true**: The value is in hexadecimal format.
    **false**: The value is not in hexadecimal format.
    **Default Value**
      N/A
  data.contents.[N].is_ignore
    boolean    **Definition**
    Case insensitive or not.
    **Constraints**
    N/A
    **Range**
    **true**: Ignore.
    **false**: Do not ignore.
    **Default Value**
      N/A
  data.contents.[N].is_uri
    boolean    **Definition**
    Whether to match the field that is the same as the content in the URL.
    **Constraints**
    N/A
    **Range**
    **true**: Match.
    **false**: Do not match.
    **Default Value**
      N/A
  data.contents.[N].offset
    integer    **Definition**
    Start position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.contents.[N].relative_position
    integer    **Definition**
    Specify the start position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.direction
    integer    **Definition**
    Direction.
    **Constraints**
    N/A
    **Range**
    **0**: client to server
    **1**: server to client
    **Default Value**
      N/A
  data.dst_port.port_type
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
  data.dst_port.ports
    string    **Definition**
    Port.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.ips_cfw_id
    string    **Definition**
    ID of a custom IPS rule in CFW.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  data.ips_id
    string    **Definition**
    IPS rule ID, which can be obtained by calling the API for obtaining the IPS rule list. The ID is the value of **data.records.ips_id**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  data.ips_name
    string    **Definition**
    IPS rule name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  data.protocol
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
  data.severity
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
  data.software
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
  data.src_port.port_type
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
  data.src_port.ports
    string    **Definition**
    Port.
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
    "ips_name": "Deletable_editable_API_verification",
    "protocol": 9,
    "severity": 0,
    "software": 0,
    "src_port": {
      "port_type": -1
    }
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
