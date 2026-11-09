# UpdateCustomerIps

This API is used to update a custom IPS rule.

- Service: CFW (CFW)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/ips/custom-rule/{{ips_cfw_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --action_type
    required    integer    body    **Definition**
    Action of a custom IPS rule. This parameter is required only if a custom IPS rule is updated.
    **Constraints**
      N/A
    **Range**
    **0**: Only logs are recorded.
    **1**: Reset/Block
    **Default Value**
      N/A
  --affected_os
    required    integer    body    **Definition**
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
    required    integer    body    **Definition**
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
  --direction
    required    integer    body    **Definition**
    Direction.
    **Constraints**
      N/A
    **Range**
    **-1**: any
    **0**: client to server
    **1**: server to client
    **Default Value**
      N/A
  --fw_instance_id
    required    string    body    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --ips_name
    required    string    body    **Definition**
    IPS rule name.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --protocol
    required    integer    body    **Definition**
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
    required    integer    body    **Definition**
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
    required    integer    body    **Definition**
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
  --contents.[N].content
    optional    string    body    **Definition**
    Content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --contents.[N].depth
    optional    integer    body    **Definition**
    End position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --contents.[N].is_hex
    optional    boolean    body    **Definition**
    Whether the packet content is in hexadecimal format.
    **Constraints**
    N/A
    **Range**
    **true**: The value is in hexadecimal format.
    **false**: The value is not in hexadecimal format.
    **Default Value**
      N/A
  --contents.[N].is_ignore
    optional    boolean    body    **Definition**
    Case insensitive or not.
    **Constraints**
    N/A
    **Range**
    **true**: Ignore.
    **false**: Do not ignore.
    **Default Value**
      N/A
  --contents.[N].is_uri
    optional    boolean    body    **Definition**
    Whether to match the field that is the same as the content in the URL.
    **Constraints**
    N/A
    **Range**
    **true**: Match.
    **false**: Do not match.
    **Default Value**
      N/A
  --contents.[N].offset
    optional    integer    body    **Definition**
    Start position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --contents.[N].relative_position
    optional    integer    body    **Definition**
    Specify the start position for feature matching.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --dst_port.port_type
    optional    integer    body    **Definition**
    Port operation type.
    **Constraints**
      N/A
    **Range**
    **-1**: any
    **0**: include
    **1**: exclude
    **Default Value**
      N/A
  --dst_port.ports
    optional    string    body    **Definition**
    Port.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
  --object_id
    optional    string    body    **Definition**
    Protected object ID. This field has been deprecated.
    **Definition**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --src_port.port_type
    optional    integer    body    **Definition**
    Port operation type.
    **Constraints**
      N/A
    **Range**
    **-1**: any
    **0**: include
    **1**: exclude
    **Default Value**
      N/A
  --src_port.ports
    optional    string    body    **Definition**
    Port.
    **Constraints**
      N/A
    **Range**
    N/A
    **Default Value**
      N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW UpdateCustomerIps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW UpdateCustomerIps --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action_type": 0,
    "affected_os": 0,
    "attack_type": 0,
    "contents": [
      {
        "content": "string",
        "depth": 0,
        "is_hex": true,
        "is_ignore": true,
        "is_uri": true,
        "offset": 0,
        "relative_position": 0
      }
    ],
    "direction": 0,
    "dst_port": {
      "port_type": 0,
      "ports": "string"
    },
    "fw_instance_id": "string",
    "ips_name": "string",
    "object_id": "string",
    "protocol": 0,
    "severity": 0,
    "software": 0,
    "src_port": {
      "port_type": 0,
      "ports": "string"
    }
  },
  "path": {
    "ips_cfw_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW UpdateCustomerIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Firewall ID.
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
    "id": "64b8978e-20c0-4b43-b178-885e3cbb380d"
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
