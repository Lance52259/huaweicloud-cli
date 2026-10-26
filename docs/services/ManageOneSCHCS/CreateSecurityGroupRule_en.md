# CreateSecurityGroupRule

Creating a Security Group Rule.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --security_group_id
    required    string    path    Indicates the security group ID.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --security_group_rule.[N].direction
    required    string    body    Indicates the direction of access traffic. Currently only supports the inbound direction. The value can be:
    * 1: Outbound traffic(Reserved)
    * 0: Inbound traffic
  --security_group_rule.[N].from_port
    required    string    body    Indicates the start port number.
    * The value ranges from 0 to 65535.
    * If the protocol type is icmp, the value of this parameter must be the same as the start port number specified for the protocol parameter.
    * If the protocol type is tcp or udp, the value of this parameter cannot be greater than the value of to_port.
    * If the protocol type is any, this parameter must be -1.
  --security_group_rule.[N].ip_protocol
    required    string    body    Indicates the protocol type. The value can be:
    * icmp
    * tcp
    * udp 
    * any: indicates that all protocols are supported.
    If the protocol type is icmp, you can obtain the start and end port numbers from the following values that are in the format of icmp name(from_port, to_port):
    * Any(-1, -1)
    * Echo(8, 0)
    * Echo reply(0, 0)
    * Fragment need DF set(3, 4)
    * Host redirect(5, 1)
    * Host TOS redirect(5, 3)
    * Host unreachable(3, 1)
    * Information reply(16, 0)
    * Information request(15, 0)
    * Net redirect(5, 0)
    * Net TOS redirect(5, 2)
    * Net unreachable(3, 0)
    * Parameter problem(12, 0)
    * Port unreachable(3, 3)
    * Protocol unreachable(3, 2)
    * Reassembly timeout(11, 1)
    * Source quench(4, 0)
    * Source route failed(3, 5)
    * Timestamp reply(14, 0)
    * Timestamp request(13, 0)
    * TTL exceeded(11, 0)
  --security_group_rule.[N].ip_ranges
    required    string    body    Indicates the remote IP address. This parameter and remote_group_id are mutually exclusive. The value can be in the subnet or IP address segment format.
    * Examples of IPv4 addresses: 192.168.5.0/255.255.255.0 (subnet format); 192.168.5.0-192.168.5.255 (IP address segment format)
  --security_group_rule.[N].to_port
    required    string    body    Indicates the end port number.
    * The value ranges from 0 to 65535.
    * If the protocol type is icmp, the value of this parameter must be the same as the end port number specified for the protocol parameter.
    * If the protocol type is tcp or udp, the value of this parameter cannot be less than the value of from_port.
    * If the protocol type is any, this parameter must be -1.
  --security_group_rule.[N].allowed_sg_id
    optional    string    body    Indicates the ID of the peer security group. This parameter and ip_ranges are mutually exclusive.(Reserved)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateSecurityGroupRule --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateSecurityGroupRule --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "security_group_rule": [
      {
        "allowed_sg_id": "value",
        "direction": "value",
        "from_port": "value",
        "ip_protocol": "value",
        "ip_ranges": "value",
        "to_port": "value"
      }
    ]
  },
  "path": {
    "security_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateSecurityGroupRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "4724276009111655000"
}
```

## Common Error Codes

No built-in error code data for this service.
