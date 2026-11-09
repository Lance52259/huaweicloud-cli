# CreateAddressGroup

This API is used to create an IP address group.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/address-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address_group.ip_version
    required    integer    body    Whether it is an IPv4 or IPv6 address group.
    The value can be 4 (IPv4 address group) or 6 (IPv6 address group).
  --address_group.name
    required    string    body    IP address group name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --address_group.description
    optional    string    body    Provides supplementary information about the IP address group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --address_group.enterprise_project_id
    optional    string    body    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --address_group.ip_extra_set.[N].ip
    optional    string    body    An IP address, IP address range, or CIDR block. Both IPv4 and IPv6 are supported.
  --address_group.ip_extra_set.[N].remarks
    optional    string    body    Provides supplementary information about the IP address, IP address range, or CIDR block.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --address_group.ip_set.[N]
    optional    array<string>    body    IP address sets in an IP address group.
    Value range: a single IP address, IP address range, or CIDR block.
    The default maximum number of IP address sets, including IP addresses, IP address ranges, and CIDR blocks, in an IP address group is 20.
  --address_group.max_capacity
    optional    integer    body    Maximum number of entries in an address group, which limits the number of addresses that can be contained in an address group.
    Value range: 0-20
    Default value: 20
  --address_group.tags.[N].key
    optional    string    body    Tag key.
    The key of the same resource must be unique.
  --address_group.tags.[N].value
    optional    string    body    Tag value
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no IP address group will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and an IP address group will be created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateAddressGroup/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateAddressGroup/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "address_group": {
      "description": "string",
      "enterprise_project_id": "string",
      "ip_extra_set": [
        {
          "ip": "string",
          "remarks": "string"
        }
      ],
      "ip_set": [
        {}
      ],
      "ip_version": 0,
      "max_capacity": 0,
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    },
    "dry_run": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateAddressGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    Request ID
  address_group.id
    string    IP address group ID, which uniquely identifies the IP address group.
    The value is a string in UUID format.
  address_group.name
    string    IP address group name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  address_group.description
    string    Provides supplementary information about the IP address group.
    The value can contain no more than 255 characters.
    The value cannot contain angle brackets (< or >).
  address_group.max_capacity
    integer    Maximum number of entries in an address group, which limits the number of addresses that can be contained in an address group.
    Value range: 0-20
    Default value: 20
  address_group.ip_set.[N]
    array<string>    IP address sets in an IP address group
    Value range: a single IP address, IP address range, or CIDR block
    The default maximum number of IP address sets, including IP addresses, IP address ranges, and CIDR blocks, in an IP address group is 20.
  address_group.ip_version
    integer    Whether it is an IPv4 or IPv6 address group
    The value can be 4 (IPv4 address group) or 6 (IPv6 address group).
  address_group.created_at
    string    Time when the IP address group is created
    UTC time in the format of yyyy-MM-ddTHH:mmss. The time is automatically generated.
  address_group.updated_at
    string    Time when the IP address group was last updated
    UTC time in the format of yyyy-MM-ddTHH:mmss. The time is automatically generated.
  address_group.tenant_id
    string    ID of the project to which the IP address group belongs
  address_group.enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  address_group.tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  address_group.tags.[N].value
    string    Tag value
  address_group.status
    string    The status of IP address group.
    Value range:
          NORMAL: normal status
          UPDATING：updating
          UPDATE_FAILED：update failed
    Default value: NORMAL
    When the status of IP address group is UPDATING, the IP address group cannot be updated again.
  address_group.status_message
    string    The status details of IP address group.
  address_group.ip_extra_set.[N].ip
    string    An IP address, IP address range, or CIDR block. Both IPv4 and IPv6 are supported.
  address_group.ip_extra_set.[N].remarks
    string    Provides supplementary information about the IP address, IP address range, or CIDR block.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "address_group": {
    "created_at": "2019-06-28T02:06:38.000+00:00",
    "description": "test",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "id": "dd18a501-fcd5-4adc-acfe-b0e2384baf08",
    "ip_extra_set": [
      {
        "ip": "192.168.5.0/24"
      },
      {
        "ip": "192.168.3.20-192.168.3.100"
      },
      {
        "ip": "192.168.3.40"
      },
      {
        "ip": "192.168.3.2"
      }
    ],
    "ip_set": [
      "192.168.5.0/24",
      "192.168.3.20-192.168.3.100",
      "192.168.3.40",
      "192.168.3.2"
    ],
    "ip_version": 4,
    "max_capacity": 20,
    "name": "AutoTester746010.580123789",
    "status": "NORMAL",
    "status_message": "",
    "tenant_id": "b2782e6708b8475c993e6064bc456bf8",
    "updated_at": "2019-06-28T02:06:38.000+00:00"
  },
  "request_id": "f568db7a-2675-4271-8747-3e3f1c6381ba"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
