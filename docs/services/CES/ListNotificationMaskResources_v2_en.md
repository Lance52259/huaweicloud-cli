# ListNotificationMaskResources

This API is used to query resources for which an alarm masking rule is applied.

- Service: CES (CES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/notification-masks/{{notification_mask_id}}/resources`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --notification_mask_id
    required    string    path    **Definition**
    Masking rule ID.
    **Constraints**
    N/A
    **Range**
    The value allows 1 to 64 characters and can only contain letters and digits.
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
  --offset
    optional    integer    query    **Definition**
    Pagination offset.
    **Constraints**
    N/A
    **Range**
    An integer ranging from 0 to 10,000.
    **Default Value**
    0
```

## Examples

```bash
hcloud CES ListNotificationMaskResources/v2 --cli-profile=profileName --project_id=value --notification_mask_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].namespace
    string    **Definition**
    Namespace of the service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value is in the service.item format. The values of **service** and **item** must start with a letter and contain only letters, digits, and underscores (_). It can contain 3 to 32 characters.
  resources.[N].dimensions.[N].name
    string    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
  resources.[N].dimensions.[N].value
    string    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Range**
    1 to 256 characters.
  count
    integer    **Definition**
    Total number of resources.
    **Range**
    [0,100]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 100,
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
