# ListQuotasDetail

This API is used to query quota details.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/billing/quotas-detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --category
    optional    string    query    **Definition**
    Type.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **host_resource**: server
    - **container_resource**: container
    **Default Value**
    N/A
  --charging_mode
    optional    string    query    **Definition**
    Billing mode.
    **Constraints**
    N/A
    **Range**
    - **packet_cycle**: yearly/monthly
    - **on_demand**: pay-per-use
    **Default Value**
    N/A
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
  --host_id_list
    optional    array<string>    query    **Definition**
    Server ID list.
    **Constraints**
    N/A
    **Range**
    A server ID contains 1 to 64 characters.
    Number of server IDs to be queried. 1 to 100 IDs are allowed.
    Use commas (,) to separate them.
    **Default Value**
    N/A
  --host_name
    optional    string    query    **Definition**
    Server name.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 256 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --quota_status
    optional    string    query    **Definition**
    Quota status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **normal**
    - **expired**
    - **freeze**
    **Default Value**
    N/A
  --resource_id
    optional    string    query    **Definition**
    Resource ID of an HSS quota.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --used_status
    optional    string    query    **Definition**
    Usage status.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **idle**
    - **used**
    **Default Value**
    N/A
  --version
    optional    string    query    **Definition**
    Enabled HSS edition.
    **Constraints**
    N/A
    **Range**
    The options are as follows:
    - **hss.version.null**: none
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListQuotasDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListQuotasDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "charging_mode": "value",
    "enterprise_project_id": "value",
    "host_id_list": [
      "value1"
    ],
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "quota_status": "value",
    "resource_id": "value",
    "used_status": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListQuotasDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  packet_cycle_num
    integer    **Definition**
    Yearly/Monthly quotas.
    **Range**
    0 to 10,000,000
  on_demand_num
    integer    **Definition**
    Pay-per-use quotas.
    **Range**
    0 to 10,000,000
  used_num
    integer    **Definition**
    Used quotas.
    **Range**
    0 to 10,000,000
  idle_num
    integer    **Definition**
    Idle quotas.
    **Range**
    0 to 10,000,000
  normal_num
    integer    **Definition**
    Normal quotas.
    **Range**
    0 to 10,000,000
  expired_num
    integer    **Definition**
    Expired quotas.
    **Range**
    0 to 10,000,000
  create_time
    integer    **Definition**
    Creation time.
    **Range**
    0 to 9,223,372,036,854,775,807
  freeze_num
    integer    **Definition**
    Frozen quotas.
    **Range**
    0 to 10,000,000
  quota_statistics_list.[N].version
    string    **Definition**
    Resource specification code.
    **Range**
    The options are as follows:
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
  quota_statistics_list.[N].total_num
    integer    **Definition**
    Total quotas.
    **Range**
    0 to 10,000,000
  total_num
    integer    **Definition**
    Total quotas.
    **Range**
    0 to 10,000,000
  data_list.[N].resource_id
    string    **Definition**
    Resource ID of an HSS quota.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].version
    string    **Definition**
    Resource specification code.
    **Range**
    The options are as follows:
    - **hss.version.basic**: basic edition
    - **hss.version.advanced**: professional edition
    - **hss.version.enterprise**: enterprise edition
    - **hss.version.premium**: premium edition
    - **hss.version.wtp**: WTP edition
    - **hss.version.container.enterprise**: container edition
  data_list.[N].quota_status
    string    **Definition**
    Quota status.
    **Range**
    The options are as follows:
    - **normal**
    - **expired**
    - **freeze**
  data_list.[N].used_status
    string    **Definition**
    Usage status.
    **Range**
    The options are as follows:
    - **idle**
    - **used**
  data_list.[N].host_id
    string    **Definition**
    Server ID.
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].host_name
    string    **Definition**
    Server name.
    **Range**
    The value can contain 1 to 128 characters.
  data_list.[N].charging_mode
    string    **Definition**
    Billing mode.
    **Range**
    - **packet_cycle**: yearly/monthly
    - **on_demand**: pay-per-use
  data_list.[N].tags.[N].key
    string    **Definition**
    Key.
    **Range**
    Each tag key can contain a maximum of 128 Unicode characters. The **key** cannot be left blank.
  data_list.[N].tags.[N].value
    string    **Definition**
    Value.
    **Range**
    Each tag value can contain a maximum of 255 Unicode characters.
  data_list.[N].expire_time
    integer    **Definition**
    Expiration time.
    **Range**
    -1 to 9,223,372,036,854,775,807. **-1** indicates that the expiration time is not specified.
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    0 to 9,223,372,036,854,775,807
  data_list.[N].shared_quota
    string    **Definition**
    Whether quotas are shared.
    **Range**
    - **shared**
    - **unshared**
  data_list.[N].enterprise_project_id
    string    **Definition**
    ID of the enterprise project that the server belongs to.
    The default value of an enterprise project ID is **0**, indicating the default enterprise project. To query servers in all enterprise projects, set this parameter to **all_granted_eps**. If you only have the permissions for a specific enterprise project, to query a server in the project, specify the enterprise project ID. Otherwise, an error will be reported due to insufficient permission.
    **Range**
    The value can contain 1 to 256 characters.
  data_list.[N].enterprise_project_name
    string    **Definition**
    Enterprise project name.
    **Range**
    The value can contain 1 to 256 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "charging_mode": "packet_cycle",
      "expire_time": -1,
      "host_id": "71a15ecc-049f-4cca-bd28-5e90aca1817f",
      "host_name": "zhangxiaodong2",
      "quota_status": "normal",
      "resource_id": "af4d08ad-2b60-4916-a5cf-8d6a23956dda",
      "shared_quota": "shared",
      "tags": [
        {
          "key": "Service",
          "value": "HSS"
        }
      ],
      "used_status": "used",
      "version": "hss.version.wtp"
    }
  ],
  "expired_num": 0,
  "freeze_num": 0,
  "idle_num": 20,
  "normal_num": 60,
  "on_demand_num": 0,
  "packet_cycle_num": 60,
  "quota_statistics_list": [
    {
      "total_num": 8,
      "version": "hss.version.basic"
    }
  ],
  "total_num": 60,
  "used_num": 40
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
