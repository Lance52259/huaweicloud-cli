# CreateResourceGroup

This API is used to create a resource group.

- Service: CES (CES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/resource-groups`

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
  --association_ep_ids.[N]
    optional    array<string>    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (default enterprise project ID) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  --comb_relation.conditions.[N].enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (ID of the default enterprise project) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.operator
    optional    string    body    **Definition**
    Instance operator, which indicates the operation relationship between the actual resource name and the resource name condition value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.resource_name
    optional    string    body    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    1 to 128 characters
    **Default Value**
    N/A
  --comb_relation.conditions.[N].instance_name.resource_name_is_ignore_case
    optional    boolean    body    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: The name is case insensitive.
    - **false**: The name is case sensitive.
    **Default Value**
    false
  --comb_relation.conditions.[N].tag.key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --comb_relation.conditions.[N].tag.operator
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
  --comb_relation.conditions.[N].tag.value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  --comb_relation.logical_operator
    optional    string    body    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - **ALL**: All conditions are matched.
    - **ANY**: Any condition is matched.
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
  --enterprise_project_id_and_tags.[N].enterprise_project_id
    optional    string    body    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].tag.key
    optional    string    body    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  --enterprise_project_id_and_tags.[N].tag.operator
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
  --enterprise_project_id_and_tags.[N].tag.value
    optional    string    body    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].operator
    optional    string    body    **Definition**
    Instance operator, which indicates the operation relationship between the actual resource name and the resource name condition value.
    **Constraints**
    N/A
    **Range**
    - **include**: include
    - **prefix**: prefix
    - **suffix**: suffix
    - **notInclude**: not included
    - **equal**: equal
    - **all**: all
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].resource_name
    optional    string    body    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    [0,128]
    **Default Value**
    N/A
  --instances.[N].instance_names.[N].resource_name_is_ignore_case
    optional    boolean    body    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: case insensitive
    - **false**: case sensitive
    **Default Value**
    false
  --instances.[N].logical_operator
    optional    string    body    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    **ALL**: All conditions are matched.
    **ANY**: Any condition is matched.
    **Default Value**
    N/A
  --instances.[N].product_name
    optional    string    body    **Definition**
    Cloud product name.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters
    **Default Value**
    N/A
  --product_names
    optional    string    body    **Definition** [CTC and CMCC do not support this parameter. ](tag:ctc,cmcc)Name of a cloud product when the resource level is cloud product. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**. Multiple cloud products are separated by semicolons (;), for example, **SERVICE.BMS,instance_id;SYS.ECS,instance_id**. **Constraints** N/A **Range** [0,10240] **Default Value** N/A
  --product_resources.[N].namespace
    optional    string    body    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
    **Default Value**
    N/A
  --product_resources.[N].product_instances.[N].first_dimension_name
    optional    string    body    **Definition**
    First-level dimension of a resource. For example, the dimension of an ECS is **instance_id**.
    **Constraints**
    N/A
    **Range**
    Resource dimension name. The value must start with a letter and allows up to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --product_resources.[N].product_instances.[N].first_dimension_value
    optional    string    body    **Definition**
    First-level dimension value of the resource, which is the resource ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --product_resources.[N].product_instances.[N].resource_name
    optional    string    body    **Definition**
    Resource name.
    **Constraints**
    N/A
    **Range**
    1 to 128 characters
    **Default Value**
    N/A
  --product_resources.[N].product_name
    optional    string    body    **Definition**
    Name of the cloud product that the resource belongs to. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters.
    **Default Value**
    N/A
  --providers
    optional    string    body    **Definition**
    Cloud service name in the **dcs,ecs** format. For details about supported cloud services (**providers**), see section "Supported Services and Resource Types" in Config API Reference.
    **Constraints**
    N/A
    **Range**
    [0,512]
    **Default Value**
    N/A
  --resource_level
    optional    string    body    **Definition**
    [CTC and CMCC do not support this parameter. ](tag:ctc,cmcc)Resource level, which indicates the effective resource scope. For a cloud product, its resources and dimensions will be added to the resource group. For a specific dimension, only resources from the dimension will be added. If no value is passed, the scope is a specific dimension.
    **Constraints**
    N/A
    **Range**
    - **product**: cloud product.
    - **dimension**: specific dimension.
    **Default Value**
    N/A
  --resources.[N].dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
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
    [0,255]
    **Default Value**
    N/A
  --type
    optional    string    body    **Definition**
    Method for adding resources to a resource group.
    **Constraints**
    N/A
    **Range**
    **EPS** (by enterprise project), **TAG** (by tag), **NAME** (by instance name[, not supported by CTC and CMCC](tag:ctc,cmcc)), **COMB** (by multiple criteria), or an empty value (manual addition).
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateResourceGroup/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateResourceGroup/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "association_ep_ids": [
      {}
    ],
    "comb_relation": {
      "conditions": [
        {
          "enterprise_project_id": "string",
          "instance_name": {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          },
          "tag": {
            "key": "string",
            "operator": "include",
            "value": "string"
          }
        }
      ],
      "logical_operator": "ALL"
    },
    "enterprise_project_id": 0,
    "enterprise_project_id_and_tags": [
      {
        "enterprise_project_id": "string",
        "tag": {
          "key": "string",
          "operator": "include",
          "value": "string"
        }
      }
    ],
    "group_name": "rg_test",
    "instances": [
      {
        "instance_names": [
          {
            "operator": "include",
            "resource_name": "string",
            "resource_name_is_ignore_case": true
          }
        ],
        "logical_operator": "ALL",
        "product_name": "string"
      }
    ],
    "product_names": "string",
    "product_resources": [
      {
        "namespace": "SYS.ECS",
        "product_instances": [
          {
            "first_dimension_name": "instance_id",
            "first_dimension_value": "4270ff17-aba3-4138-89fa-820594c39755",
            "resource_name": "string"
          }
        ],
        "product_name": "string"
      }
    ],
    "providers": "string",
    "resource_level": "product",
    "resources": [
      {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "4270ff17-aba3-4138-89fa-820594c39755"
          }
        ],
        "namespace": "SYS.ECS"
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
hcloud CES CreateResourceGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  group_id
    string    **Definition**
    Resource group ID.
    **Constraints**
    N/A
    **Range**
    The value starts with rg and is followed by 22 characters that may include letters, digits, or a combination of both. It can contain 2 to 24 characters.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "group_id": "rg0123456789xxx"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
