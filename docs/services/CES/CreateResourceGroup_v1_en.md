# CreateResourceGroup

This API is used to create a resource group. With resource groups, you can easily manage resources by service and view monitoring and alarm information by group.

- Service: CES (CES)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/resource-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_name
    required    string    body    **Definition**
    Resource group name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    body    **Definition**
    ID of the enterprise project that a resource group belongs to.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (default enterprise project ID) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  --relation_ids.[N]
    optional    array<string>    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (default enterprise project ID) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  --resources.[N].dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --resources.[N].dimensions.[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --resources.[N].namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --resources.[N].relation_id
    optional    string    body    **Definition**
    Association ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters. It can contain digits, letters, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --tags.[N].key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --tags.[N].operator
    optional    string    body    **Definition**
    Tag operator, which indicates the relationship between the tag key and value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal. If **operator** is **equal** and **value** is an empty string, all tag values of the key are matched.
    - **all**: all
    **Default Value**
    N/A
  --tags.[N].value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    0 to 43 characters
    **Default Value**
    N/A
  --type
    optional    string    body    **Definition**
    Method for adding resources to a resource group.
    **Constraints**
    N/A
    **Range**
    The value can only be **EPS** (synchronizing resources from enterprise projects) or **TAG** (dynamic tag matching). If this parameter is not specified, resources are manually added.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateResourceGroup/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateResourceGroup/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enterprise_project_id": 0,
    "group_name": "string",
    "relation_ids": [
      {}
    ],
    "resources": [
      {
        "dimensions": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "namespace": "SYS.ECS",
        "relation_id": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "operator": "include",
        "value": "string"
      }
    ],
    "type": "TAG"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateResourceGroup/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  group_id
    string    **Definition**
    Resource group ID, for example, **rg1606377637506DmVOENVyL**.
    **Constraints**
    N/A
    **Range**
    The value starts with **rg** and is followed by 22 characters of letters, digits, or a combination of both.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "group_id": "rg1606377637506DmVOENVyL"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
