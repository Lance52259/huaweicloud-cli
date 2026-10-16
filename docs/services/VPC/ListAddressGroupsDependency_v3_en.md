# ListAddressGroupsDependency

This API is used to query the IDs and names of the network ACLs or security groups associated with an IP address group.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/list-address-groups-dependency`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**:
    ID of the enterprise project that an IP address group belongs to that will be used as a filter.
    **Range**:
    N/A.
  --id
    optional    string    query    **Definition**:
    ID of an IP address group that will be used as a filter.
    **Range**:
    N/A.
```

## Examples

```bash
hcloud VPC ListAddressGroupsDependency/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**:
    Request ID.
    **Range**:
    N/A.
  address_groups.[N].id
    string    **Definition**:
    ID of an IP address group. After an IP address group is created, an IP address group ID is generated, which uniquely identifies the IP address group.
    **Range**:
    The value is in UUID format with hyphens (-).
  address_groups.[N].enterprise_project_id
    string    **Definition**:
    ID of the enterprise project that an IP address group belongs to.
    **Range**:
    The value is **0** or a string that contains a maximum of 36 characters in the UUID format with hyphens (-). **0** indicates the default enterprise project.
  address_groups.[N].dependency.[N].type
    string    **Definition**:
    Type of the resource associated with an IP address group.
    **Range**:
    - **sg**: An IP address group is associated with a security group.
    - **acl**: An IP address group is associated with a network ACL.
  address_groups.[N].dependency.[N].instance_id
    string    **Definition**:
    ID of the resource associated with an IP address group.
    **Range**:
    The value is in UUID format with hyphens (-).
  address_groups.[N].dependency.[N].instance_name
    string    **Definition**:
    Name of the resource associated with an IP address group.
    **Range**:
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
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
      "dependency": [
        {
          "instance_id": "8197f5f0-4b73-40c6-b041-8b97271afaef",
          "instance_name": "fw-test",
          "type": "acl"
        },
        {
          "instance_id": "9a644a13-198f-4f34-b2ab-227632131f71",
          "instance_name": "sg-test",
          "type": "sg"
        }
      ],
      "enterprise_project_id": "0",
      "id": "551691cf-400a-43f2-8e12-576c34558e52"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "551691cf-400a-43f2-8e12-576c34558e52"
  },
  "request_id": "8ede499276cf61d82bea7afde3ace82d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
