# ShowResourceGroup

This API is used to query resources in a resource group by resource group ID. This API has been deprecated. You are advised to use the V2 APIs. For details, see [Querying Resources of a Specified Dimension for a Specified Service Type in a Resource Group](ListResourceGroupsServicesResources.xml).

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/resource-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
  --dname
    optional    string    query    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 131 characters. It can include letters, digits, underscores (_), hyphens (-), slashes (/), number signs (#), backslashes (\), and parentheses.
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Maximum number of records that can be queried at a time.
    **Constraints**
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --namespace
    optional    string    query    **Definition**
    Resource type, that is, namespace. For example, the namespace of an ECS is **SYS.ECS**. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us.api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). The value can contain 3 to 32 characters.
    **Default Value**
    N/A
  --start
    optional    string    query    **Definition**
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

Run `hcloud CES ShowResourceGroup/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ShowResourceGroup/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "dname": "value",
    "limit": "value",
    "namespace": "value",
    "start": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ShowResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_name
    string    **Definition**
    Resource group name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
    **Default Value**
    N/A
  group_id
    string    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters that may include letters, digits, or a combination of both. It can contain 2 to 24 characters.
    **Default Value**
    N/A
  resources.[N].namespace
    string    **Definition**
    Resource type, that is, namespace. For example, the namespace of an ECS is **SYS.ECS**. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us.api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_).
    **Default Value**
    N/A
  resources.[N].dimensions.[N].name
    string    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  resources.[N].dimensions.[N].value
    string    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  resources.[N].status
    string    **Definition**
    Health status of a resource group.
    **Constraints**
    N/A
    **Range**
    - **health**: No alarms are generated.
    - **unhealth**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
    **Default Value**
    N/A
  resources.[N].event_type
    integer    **Definition**
    (Deprecated) Event type.
    **Range**
    N/A
  status
    string    **Definition**
    Health status of a resource group.
    **Constraints**
    N/A
    **Range**
    - **health**: No alarms are generated.
    - **unhealth**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
    **Default Value**
    N/A
  create_time
    integer    **Definition**
    Time when the resource group was created. The value is a UNIX timestamp in milliseconds. Example: **1603819753000**.
    **Constraints**
    N/A
    **Range**
    [1,9223372036854775807]
    **Default Value**
    N/A
  meta_data.count
    integer    **Definition**
    Number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    [0,2147483647]
    **Default Value**
    N/A
  meta_data.total
    integer    **Definition**
    Total number of records.
    **Constraints**
    N/A
    **Range**
    [0,2147483647]
    **Default Value**
    N/A
  meta_data.marker
    string    **Definition**
    Start of the next page, which is used for pagination.
    **Constraints**
    N/A
    **Range**
    [1,9999]
    **Default Value**
    N/A
  enterprise_project_id
    string    **Definition**
    Enterprise project associated with the resource group upon its creation. The default value **0** indicates that the enterprise project **default** is associated with the resource group.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (default enterprise project ID) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": 1604476378000,
  "enterprise_project_id": "0",
  "group_id": "rg16044763786104XvXvl00a",
  "group_name": "ResourceGroup-Test-01",
  "meta_data": {
    "count": 0,
    "marker": "",
    "total": 2
  },
  "resources": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "6cffb0bd-fd37-400f-ae6f-8f4be021ff7e"
        }
      ],
      "event_type": 0,
      "namespace": "SYS.ECS",
      "status": "health"
    },
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "e37d6238-9dd3-4720-abcc-eb9f8fb08ca0"
        }
      ],
      "event_type": 0,
      "namespace": "SYS.ECS",
      "status": "health"
    }
  ],
  "status": "health"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
