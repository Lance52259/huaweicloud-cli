# ListResourceGroupsServicesResources

This API is used to query resources of a specified dimension for a specified resource type in a resource group.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/resource-groups/{{group_id}}/services/{{service}}/resources`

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
  --service
    required    string    path    **Definition**
    Service type, for example, **SYS.ECS**.
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must be a string, starting with a letter and containing only letters, digits, and underscores (_). The value can contain 3 to 32 characters.
    **Default Value**
    N/A
  --dim_name
    optional    string    query    **Definition**
    Resource dimension.
    **Constraints**
    N/A
    **Range**
    A dimension allows up to 32 characters and can contain only letters, digits, and these characters: _-#/(). Use commas (,) to separate multiple dimensions. The value can contain 1 to 131 characters.
    **Default Value**
    N/A
  --dim_value
    optional    string    query    **Definition**
    Resource dimension value. Fuzzy match is not supported. If a resource has multiple dimensions, you can specify one of them.
    **Constraints**
    N/A
    **Range**
    1 to 1,027 characters.
    **Default Value**
    N/A
  --event_status
    optional    string    query    **Definition**
    Filters events by alarm status.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **health**: resources that have event alarm rules set but do not trigger event alarms.
    - **unhealthy**: resources that have event alarm rules set and trigger event alarms.
    - **no_alarm_rule**: resources that do not have event alarm rules set.
    **Default Value**
    N/A
  --extend_relation_id
    optional    string    query    **Definition**
    Enterprise project ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters and can contain only letters, digits, and hyphens (-).
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    1 to 100.
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 0 to 10,000.
    **Default Value**
    0
  --product_name
    optional    string    query    **Definition**
    Name of the cloud product that the resource belongs to. Generally, the value format is *Service namespace,First-level dimension of the service*, for example, **SYS.ECS,instance_id**.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters.
    **Default Value**
    N/A
  --resource_name
    optional    string    query    **Definition**
    Resource name.
    **Constraints**
    N/A
    **Range**
    1 to 128 characters.
    **Default Value**
    N/A
  --status
    optional    string    query    **Definition**
    Status of alarms to filter.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **health**: resources that have alarm rules set but do not trigger alarms.
    - **unhealthy**: resources that have alarm rules set and trigger alarms.
    - **no_alarm_rule**: resources that do not have alarm rules set.
    **Default Value**
    N/A
  --tag
    optional    string    query    **Definition**
    Resource tag information. The format is "[key]":"[value]", for example: **"ssss":"1111"**.
    **Constraints**
    N/A
    **Range**
    0 to 500 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListResourceGroupsServicesResources/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListResourceGroupsServicesResources/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value",
    "service": "value"
  },
  "query": {
    "dim_name": "value",
    "dim_value": "value",
    "event_status": "value",
    "extend_relation_id": "value",
    "limit": "value",
    "offset": 1,
    "product_name": "value",
    "resource_name": "value",
    "status": "value",
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListResourceGroupsServicesResources/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    **Definition**
    Total number of resources.
    **Range**
    0–10,000
  resources.[N].status
    string    **Definition**
    Filters events by alarm status.
    **Range**
    The value can be:
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resources.[N].dimensions.[N].name
    string    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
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
  resources.[N].tags
    string    **Definition**
    Resource tag information. The value is a JSON string in the format of *key/value*, for example, **"{\"sss\":\"aaa\"}"**.
    **Range**
    The value can be:
    0 to 10,240 characters.
  resources.[N].enterprise_project_id
    string    **Definition**
    Enterprise project ID.
    **Range**
    The value allows 1 to 128 characters and can contain only letters, digits, and hyphens (-).
  resources.[N].event_status
    string    **Definition**
    Filters events by alarm status.
    **Range**
    The value can be:
    - **health**: No alarms are generated.
    - **unhealthy**: An alarm is generated.
    - **no_alarm_rule**: No alarm rules have been set.
  resources.[N].resource_name
    string    **Definition**
    Resource name.
    **Range**
    0 to 128 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1000,
  "resources": [
    {
      "dimensions": [
        {
          "name": "instance_id",
          "value": "4270ff17-aba3-4138-89fa-820594c39755"
        }
      ],
      "status": "health"
    }
  ]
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
