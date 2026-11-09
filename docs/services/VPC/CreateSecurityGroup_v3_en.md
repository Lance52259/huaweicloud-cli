# CreateSecurityGroup

This API is used to create a security group.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/security-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --security_group.name
    required    string    body    Security group name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no security group will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a security group will be created.
  --security_group.description
    optional    string    body    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --security_group.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a security group, associate the enterprise project ID with the security group.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --security_group.tags.[N].key
    optional    string    body    Tag key.
    The key of the same resource must be unique.
  --security_group.tags.[N].value
    optional    string    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateSecurityGroup/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateSecurityGroup/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "security_group": {
      "description": "string",
      "enterprise_project_id": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateSecurityGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID
  security_group.id
    string    Security group ID, which uniquely identifies the security group.
    The value is in UUID format with hyphens (-).
  security_group.name
    string    Security group name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  security_group.description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_group.project_id
    string    ID of the project to which the security group belongs
  security_group.created_at
    string    Time when the security group is created
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group.updated_at
    string    Time when the security group is updated
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group.enterprise_project_id
    string    ID of the enterprise project to which the security group belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  security_group.tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  security_group.tags.[N].value
    string    Tag value
  security_group.security_group_rules.[N].id
    string    Security group rule ID, which uniquely identifies the security group rule.
    The value is in UUID format with hyphens (-).
  security_group.security_group_rules.[N].description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_group.security_group_rules.[N].security_group_id
    string    ID of the security group to which the security group rule belongs.
  security_group.security_group_rules.[N].direction
    string    Inbound or outbound direction of a security group rule.
    The value can be ingress (inbound direction) or egress (outbound direction).
  security_group.security_group_rules.[N].protocol
    string    Protocol type.
    The value can be icmp, tcp, udp, icmpv6 or an IP protocol number.
    If the parameter is left blank, all protocols are supported. When the protocol is icmpv6, IP version should be IPv6. When the protocol is icmp, IP version should be IPv4.
  security_group.security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
    If you do not set this parameter, IPv4 is used by default.
  security_group.security_group_rules.[N].multiport
    string    Port or port range.
    The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22,3389,80).
  security_group.security_group_rules.[N].action
    string    Action of the security group rule.
    The value can be allow or deny.
    The default value is deny.
  security_group.security_group_rules.[N].priority
    integer    Rule priority.
    The value is from 1 to 100. The value 1 indicates the highest priority.
  security_group.security_group_rules.[N].remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_address_group_id.
  security_group.security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameters remote_group_id and remote_address_group_id.
  security_group.security_group_rules.[N].remote_address_group_id
    string    ID of the remote IP address group.
    Value range: ID of an existing IP address group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_group_id.
  security_group.security_group_rules.[N].created_at
    string    Time when the security group rule is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group.security_group_rules.[N].updated_at
    string    Time when the security group rule is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group.security_group_rules.[N].project_id
    string    ID of the project to which the security group rule belongs.
  security_group.security_group_rules.[N].enabled
    boolean    Whether to enable a security group rule.
    Value range: true or false.
    Default value: true.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "a8cf4f79ca3c22ca685e7e8872e8c20b",
  "security_group": {
    "created_at": "2020-07-09T05:56:27Z",
    "description": "security group description",
    "enterprise_project_id": "0",
    "id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
    "name": "security_group_1",
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "security_group_rules": [
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "ingress",
        "enabled": true,
        "ethertype": "IPv6",
        "id": "f11a3824-ac19-4fad-b4f1-c5f4a6dd0a80",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "egress",
        "enabled": true,
        "ethertype": "IPv6",
        "id": "3d6480e8-9ea4-46dc-bb1b-8db190cd5677",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "egress",
        "enabled": true,
        "ethertype": "IPv4",
        "id": "9581f18c-1fdd-43da-ace9-7758a56ef28a",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      },
      {
        "action": "allow",
        "created_at": "2020-07-09T05:56:27Z",
        "description": "",
        "direction": "ingress",
        "enabled": true,
        "ethertype": "IPv4",
        "id": "a3ba270e-e58b-432d-a912-aeb7eace9fb8",
        "multiport": null,
        "priority": 100,
        "project_id": "060576782980d5762f9ec014dd2f1148",
        "protocol": null,
        "remote_address_group_id": null,
        "remote_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "remote_ip_prefix": null,
        "security_group_id": "69c999ad-d9ef-4d79-94fd-35e6ceb75325",
        "updated_at": "2020-07-09T05:56:27Z"
      }
    ],
    "updated_at": "2020-07-09T05:56:27Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
