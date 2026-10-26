# ListAlarmTemplates

This API is used to query the alarm template list.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/alarm-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim_name
    optional    string    query    **Definition**
    Resource dimension name.
    **Constraints**
    N/A
    **Range**
    A dimension allows up to 32 characters and can contain only letters, digits, and these characters: _-#/(). Use commas (,) to separate multiple dimensions. The value can contain 1 to 131 characters.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 1 to 100.
    **Default Value**
    100
  --namespace
    optional    string    query    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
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
    Product name. It needs to be specified when product alarm rules with multiple dimensions are created. Generally, the value format is Service namespace,First-level dimension of the service, for example, **SYS.ECS,instance_id**.
    **Constraints**
    N/A
    **Range**
    0 to 128 characters.
    **Default Value**
    N/A
  --template_name
    optional    string    query    Name of an alarm template. The name must start with a letter and can contain 1 to 128 characters, including letters, digits, underscores (_), and hyphens (-). Fuzzy match is supported.
  --template_type
    optional    string    query    **Definition**
    Template type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **system**: default metric template.
    - **custom**: custom metric template.
    - **system_event**: default event template.
    - **custom_event**: custom event template.
    - **system_custom_event**: all event templates.
    **Default Value**
    If this parameter is not transferred, all metric templates are returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListAlarmTemplates/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListAlarmTemplates/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim_name": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "product_name": "value",
    "template_name": "value",
    "template_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListAlarmTemplates/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  alarm_templates.[N].template_id
    string    **Definition**
    Alarm template ID.
    **Constraints**
    N/A
    **Range**
    The value starts with **at** and can contain letters and digits. It can contain 2 to 64 characters.
    **Default Value**
    N/A
  alarm_templates.[N].template_name
    string    **Definition**
    Alarm template name.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 128 characters. It must start with a letter and can only contain letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  alarm_templates.[N].template_type
    string    Type of an alarm template. **custom** indicates custom alarm templates, and **system** indicates default alarm templates.
  alarm_templates.[N].create_time
    string    **Definition**
    Time when an alarm template was created.
    **Range**
    N/A
  alarm_templates.[N].template_description
    string    **Definition**
    Alarm template description.
    **Constraints**
    N/A
    **Range**
    [0,256]
    **Default Value**
    An empty string
  count
    integer    **Definition**
    Total number of alarm templates.
    **Range**
    10 to 9,999,999 characters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_templates": [
    {
      "create_time": "2006-01-02T15:04:05.000Z",
      "template_description": "hello world",
      "template_id": "at1628592157541dB1klWgY6",
      "template_name": "my_template",
      "template_type": "custom"
    }
  ],
  "count": 100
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
