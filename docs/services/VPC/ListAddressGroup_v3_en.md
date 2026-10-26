# ListAddressGroup

This API is used to query IP address groups based on filter criteria.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/address-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    optional    array<string>    query    Provides supplementary information about an IP address group, which can be used to filter the IP address group. Multiple descriptions can be specified for filtering.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --id
    optional    array<string>    query    Unique ID of an IP address group, which can be used to filter the IP address group. Multiple IDs can be specified for filtering.
  --ip_version
    optional    integer    query    Version of IP addresses in an IP address group, which can be used to filter the IP address group. Currently, only IPv4 is supported.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Name of an IP address group, which can be used to filter the IP address group. Multiple names can be specified for filtering.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListAddressGroup/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListAddressGroup/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "enterprise_project_id": "value",
    "id": [
      "value1"
    ],
    "ip_version": 1,
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListAddressGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  address_groups.[N].id
    string    IP address group ID, which uniquely identifies the IP address group.
    The value is a string in UUID format.
  address_groups.[N].name
    string    IP address group name.
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  address_groups.[N].description
    string    Provides supplementary information about the IP address group.
    The value can contain no more than 255 characters.
    The value cannot contain angle brackets (< or >).
  address_groups.[N].max_capacity
    integer    Maximum number of entries in an address group, which limits the number of addresses that can be contained in an address group.
    Value range: 0-20
    Default value: 20
  address_groups.[N].ip_set.[N]
    array<string>    IP address sets in an IP address group
    Value range: a single IP address, IP address range, or CIDR block
    The default maximum number of IP address sets, including IP addresses, IP address ranges, and CIDR blocks, in an IP address group is 20.
  address_groups.[N].ip_version
    integer    Whether it is an IPv4 or IPv6 address group
    The value can be 4 (IPv4 address group) or 6 (IPv6 address group).
  address_groups.[N].created_at
    string    Time when the IP address group is created
    UTC time in the format of yyyy-MM-ddTHH:mmss. The time is automatically generated.
  address_groups.[N].updated_at
    string    Time when the IP address group was last updated
    UTC time in the format of yyyy-MM-ddTHH:mmss. The time is automatically generated.
  address_groups.[N].tenant_id
    string    ID of the project to which the IP address group belongs
  address_groups.[N].enterprise_project_id
    string    Enterprise project ID.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  address_groups.[N].tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  address_groups.[N].tags.[N].value
    string    Tag value
  address_groups.[N].status
    string    The status of IP address group.
    Value range:
          NORMAL: normal status
          UPDATING：updating
          UPDATE_FAILED：update failed
    Default value: NORMAL
    When the status of IP address group is UPDATING, the IP address group cannot be updated again.
  address_groups.[N].status_message
    string    The status details of IP address group.
  address_groups.[N].ip_extra_set.[N].ip
    string    An IP address, IP address range, or CIDR block. Both IPv4 and IPv6 are supported.
  address_groups.[N].ip_extra_set.[N].remarks
    string    Provides supplementary information about the IP address, IP address range, or CIDR block.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "address_groups": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "dd18a501-fcd5-4adc-acfe-b0e2384baf08"
  },
  "request_id": "e51fa17c-3259-4122-afb1-9c03d4ef5408"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
