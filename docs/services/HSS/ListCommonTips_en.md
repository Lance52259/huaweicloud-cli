# ListCommonTips

This API is used to obtain some prompt information.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/common/tips`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    Number of records displayed on each page. The default value is **200**.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --type
    optional    string    query    Information type. The options are as follows:
    - **host_name**: server name
    - **host_id**: server ID
    - **public_ip**: EIP
    - **private_ip**: private IP address
    - **vpc_id**: VPC ID
    - **cluster_id**: cluster ID
    - **host_tags**: server tag
```

## Examples

```bash
hcloud HSS ListCommonTips --cli-profile=profileName --project_id=value --limit=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  host_name.data_list.[N]
    array<string>    Prompt list.
  host_name.total_num
    integer    Total number of messages
  host_id.data_list.[N]
    array<string>    Prompt list.
  host_id.total_num
    integer    Total number of messages
  public_ip.data_list.[N]
    array<string>    Prompt list.
  public_ip.total_num
    integer    Total number of messages
  private_ip.data_list.[N]
    array<string>    Prompt list.
  private_ip.total_num
    integer    Total number of messages
  vpc_id.data_list.[N]
    array<string>    Prompt list.
  vpc_id.total_num
    integer    Total number of messages
  cluster_id.data_list.[N]
    array<string>    Prompt list.
  cluster_id.total_num
    integer    Total number of messages
  host_tags.data_list.[N].key
    string    Resource tag key
  host_tags.data_list.[N].values.[N]
    array<string>    Resource tag values
  host_tags.total_num
    integer    Total number of resource tags
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_id": {
    "data_list": [
      "cb5a8193-be3a-11f0-8f82-0255ac100b06"
    ],
    "total_num": 6
  },
  "host_id": {
    "data_list": [],
    "total_num": null
  },
  "host_name": {
    "data_list": [],
    "total_num": null
  },
  "host_tags": {
    "data_list": [
      {
        "key": "\u0026",
        "values": [
          "1"
        ]
      }
    ],
    "total_num": 1
  },
  "private_ip": {
    "data_list": [],
    "total_num": null
  },
  "public_ip": {
    "data_list": [],
    "total_num": null
  },
  "vpc_id": {
    "data_list": [],
    "total_num": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
