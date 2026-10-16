# ShowResourceGroup

This API is used to query details of a resource group.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/resource-groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud CES ShowResourceGroup/v2 --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  group_name
    string    **Definition**
    Resource group name.
    **Range**
    The value allows 1 to 128 characters. It can only contain letters, digits, hyphens (-), and underscores (_).
  group_id
    string    **Definition**
    Resource group ID.
    **Range**
    The value starts with **rg** and is followed by 22 characters that can include letters and digits. 2 to 24 characters.
  create_time
    string    **Definition**
    Time when a resource group was created.
    **Range**
    N/A
  update_time
    string    **Definition**
    Time when a resource group was modified.
    **Range**
    N/A
  enterprise_project_id
    string    **Definition**
    ID of the enterprise project that a resource group belongs to.
    **Range**
    The value can contain letters, digits, and hyphens (-). It can be **0** (ID of the default enterprise project).
  type
    string    **Definition**
    Method of adding or matching resources.
    **Range**
    The value can be:
    - **EPS**: by enterprise project.
    - **TAG**: by tag.
    - **NAME**: by instance name.
    - **COMB**: by multiple criteria.
    - **Manual**: manual addition.
  association_ep_ids.[N]
    array<string>    Enterprise Project ID.
  tags.[N].key
    string    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  tags.[N].operator
    string    **Definition**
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
  tags.[N].value
    string    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  instances.[N].product_name
    string    **Definition**
    Cloud product name.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters
    **Default Value**
    N/A
  instances.[N].logical_operator
    string    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    **ALL**: All conditions are matched.
    **ANY**: Any condition is matched.
    **Default Value**
    N/A
  instances.[N].instance_names.[N].resource_name
    string    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    [0,128]
    **Default Value**
    N/A
  instances.[N].instance_names.[N].operator
    string    **Definition**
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
  instances.[N].instance_names.[N].resource_name_is_ignore_case
    boolean    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: case insensitive
    - **false**: case sensitive
    **Default Value**
    false
  comb_relation.logical_operator
    string    **Definition**
    Logical operator.
    **Constraints**
    N/A
    **Range**
    - **ALL**: All conditions are matched.
    - **ANY**: Any condition is matched.
    **Default Value**
    N/A
  comb_relation.conditions.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value can be **0** (ID of the default enterprise project) or consists of digits, letters, or hyphens (-).
    **Default Value**
    N/A
  comb_relation.conditions.[N].instance_name.resource_name
    string    **Definition**
    Resource name condition value.
    **Constraints**
    N/A
    **Range**
    1 to 128 characters
    **Default Value**
    N/A
  comb_relation.conditions.[N].instance_name.operator
    string    **Definition**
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
  comb_relation.conditions.[N].instance_name.resource_name_is_ignore_case
    boolean    **Definition**
    Resource name (case insensitive).
    **Constraints**
    N/A
    **Range**
    - **true**: The name is case insensitive.
    - **false**: The name is case sensitive.
    **Default Value**
    false
  comb_relation.conditions.[N].tag.key
    string    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  comb_relation.conditions.[N].tag.operator
    string    **Definition**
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
  comb_relation.conditions.[N].tag.value
    string    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  related_ep_ids.[N]
    array<string>    **Definition**
    Enterprise project ID. For details about how to query the enterprise project ID, see [[Obtaining a Project ID](https://support.huaweicloud.com/en-us/api-ces/ces_03_0057.html)](tag:hc)[[Obtaining a Project ID](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0057.html)](tag:hk)[[Obtaining a Project ID](https://support.huaweicloud.com/eu/api-ces/ces_03_0057.html)](tag:hws_eu)[[Obtaining a Project ID](ces_03_0057.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    0 or 32 characters.
  enterprise_project_id_and_tags.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  enterprise_project_id_and_tags.[N].tag.key
    string    **Definition**
    TMS tag key specifications.
    **Constraints**
    N/A
    **Range**
    [1,128]
    **Default Value**
    N/A
  enterprise_project_id_and_tags.[N].tag.operator
    string    **Definition**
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
  enterprise_project_id_and_tags.[N].tag.value
    string    **Definition**
    TMS tag value specifications.
    **Constraints**
    N/A
    **Range**
    [0,255]
    **Default Value**
    N/A
  status
    string    **Definition**
    Metric monitoring status.
    **Range**
    The value can be:
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  event_status
    string    **Definition**
    Event monitoring status.
    **Range**
    The value can be:
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resource_statistics.unhealthy
    integer    **Definition**
    Number of resources with active alarms.
    **Range**
    0–9,999,999
  resource_statistics.total
    integer    **Definition**
    Total number of resources.
    **Range**
    0–9,999,999
  resource_statistics.event_unhealthy
    integer    **Definition**
    Number of resources with active alarms.
    **Range**
    0–9,999,999
  resource_statistics.namespaces
    integer    **Definition**
    Number of resource types.
    **Range**
    0–9,999,999
  resource_level
    string    **Definition**
    Resource level.
    **Range**
    The value can be:
    - **product**: cloud product.
    - **dimension**: specific dimension.
  product_names
    string    **Definition**
    Name of a cloud product when the resource level is cloud product. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**. Multiple cloud products are separated by semicolons (;), for example, **SERVICE.BMS,instance_id;SYS.ECS,instance_id**.
    **Range**
    0 to 10,240 characters.
  ep_resource_statistics.[N].extend_relation_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    0 to 64 characters.
  ep_resource_statistics.[N].unhealthy
    integer    **Definition**
    Number of resources with active alarms.
    **Range**
    0–9,999,999
  ep_resource_statistics.[N].total
    integer    **Definition**
    Total number of resources.
    **Range**
    0–9,999,999
  ep_resource_statistics.[N].event_unhealthy
    integer    **Definition**
    Number of resources with active alarms.
    **Range**
    0–9,999,999
  ep_resource_statistics.[N].namespaces
    integer    **Definition**
    Number of resource types.
    **Range**
    0–9,999,999
  association_alarm_templates.[N].template_id
    string    **Definition**
    Alarm template ID.
    **Range**
    The value starts with **at** and allows 2 to 64 characters. It can contain only letters and digits.
  association_alarm_templates.[N].template_name
    string    **Definition**
    Alarm template name.
    **Range**
    The value must start with a letter and allows 1 to 128 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2006-01-02T15:04:05.000Z",
  "enterprise_project_id": "0",
  "group_id": "rg0123456789xxxx",
  "group_name": "band",
  "tags": [
    {
      "key": "Resource",
      "value": "VPC"
    },
    {
      "key": "Usage",
      "value": "Tmp"
    }
  ],
  "type": "TAG"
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
### Error response example (HTTP 404)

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
