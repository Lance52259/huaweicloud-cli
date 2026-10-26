# ListResourceGroup

This API is used to query all created resource groups.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/resource-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    optional    string    query    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --group_name
    optional    string    query    **Definition**
    Resource group name.
    **Constraints**
    N/A
    **Range**
    It allows 1 to 128 characters and can contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be queried at a time.
    **Constraints**
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --start
    optional    integer    query    **Definition**
    Pagination start value.
    **Constraints**
    N/A
    **Range**
    [0,9999999]
    **Default Value**
    0
  --status
    optional    string    query    **Definition**
    Health status of a resource group.
    **Constraints**
    N/A
    **Range**
    - **health**: No alarms are generated.
    - **unhealth**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListResourceGroup/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListResourceGroup/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "start": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_groups.[N].group_name
    string    **Definition**
    Resource group name.
    **Range**
    It allows 1 to 128 characters and can contain letters, digits, underscores (_), and hyphens (-).
  resource_groups.[N].type
    string    **Definition**
    Method of adding or matching resources.
    **Range**
    **EPS** (by enterprise project), **TAG** (by tag), **NAME** (by instance name), **COMB** (by multiple criteria), or **Manual**/an empty value (manual addition).
  resource_groups.[N].relation_ids.[N]
    array<string>    **Definition**
    Enterprise project ID.
    **Range**
    The value can contain letters, digits, and hyphens (-). It can be **0** (ID of the default enterprise project).
  resource_groups.[N].group_id
    string    **Definition**
    Resource group ID.
    **Range**
    The value starts with **rg** and is followed by 22 characters that can include letters and digits. 2 to 24 characters.
  resource_groups.[N].create_time
    integer    **Definition**
    Time when the resource group was created. The value is a UNIX timestamp in milliseconds. Example: **1603819753000**
    **Range**
    [0,9223372036854775807]
  resource_groups.[N].instance_statistics.unhealth
    integer    **Definition**
    Number of resources in the **Alarm** state in the resource group.
    **Range**
    [0,2147483647]
  resource_groups.[N].instance_statistics.total
    integer    **Definition**
    Total number of resources in the resource group.
    **Range**
    [0,2147483647]
  resource_groups.[N].instance_statistics.type_statistics
    integer    **Definition**
    Number of resource types in the resource group. For example, if ECS, EIP, and bandwidth are added to the resource group, the value is **2**.
    **Range**
    [0,2147483647]
  resource_groups.[N].status
    string    **Definition**
    Health status of a resource group.
    **Range**
    - **health**: No alarms are generated.
    - **unhealth**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resource_groups.[N].enterprise_project_id
    string    **Definition**
    ID of the enterprise project that a resource group belongs to.
    **Range**
    The value can contain letters, digits, and hyphens (-). It can be **0** (ID of the default enterprise project).
  resource_groups.[N].resources.[N].relation_id
    string    **Definition**
    Alarm rule ID or resource group ID.
    **Range**
    N/A
  resource_groups.[N].resources.[N].namespace
    string    **Definition**
    Metric namespace.
    **Range**
    N/A
  resource_groups.[N].resources.[N].dimensions.[N].name
    string    **Definition**
    Monitoring dimension name. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-). 1 to 32 characters.
  resource_groups.[N].resources.[N].dimensions.[N].value
    string    **Definition**
    Monitoring dimension value, for example, the ECS ID.
    **Range**
    [0,256]
  resource_groups.[N].resources.[N].status
    string    **Definition**
    Resource health status.
    **Range**
    - **health**: No alarms are generated.
    - **unhealth**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  meta_data.total
    integer    **Definition**
    Total number of records.
    **Range**
    [0,2147483647]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": {
    "total": 5
  },
  "resource_groups": [
    {
      "create_time": 1606374365000,
      "enterprise_project_id": "0",
      "group_id": "rg16063743652226ew93e64p",
      "group_name": "ResourceGroup-Test01",
      "instance_statistics": {
        "total": 10,
        "type_statistics": 1,
        "unhealth": 2
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "unhealth",
      "type": "TAG"
    },
    {
      "create_time": 1606327955000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327955657LRj1lrE4y",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606327947000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327947514v9OWqAD3N",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606327946000,
      "enterprise_project_id": "0",
      "group_id": "rg1606327946625PYogr059N",
      "group_name": "RS",
      "instance_statistics": {
        "total": 2,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    },
    {
      "create_time": 1606325669000,
      "enterprise_project_id": "0",
      "group_id": "rg1606325669900Rk4eKkLMZ",
      "group_name": "ResourceGroupCorrect_2",
      "instance_statistics": {
        "total": 1,
        "type_statistics": 1,
        "unhealth": 0
      },
      "relation_ids": [
        "0"
      ],
      "resources": [],
      "status": "no_alarm_rule",
      "type": "TAG"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
