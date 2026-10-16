# ModifyRecyclePolicy

This API is used to update the recycle bin policy.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/recycle`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --default_use_recycle
    optional    boolean    body    **Definition**
    Whether to use the recycle bin.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --retention_days
    optional    integer    body    **Definition**
    Retention days.
    **Constraints**
    N/A
    **Range**
    1–7
    **Default Value**
    N/A
```

## Examples

```bash
hcloud RocketMQ ModifyRecyclePolicy --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  retention_days
    integer    **Definition**
    Retention days.
    **Constraints**
    N/A
    **Range**
    1–7
    **Default Value**
    N/A
  default_use_recycle
    boolean    **Definition**
    Whether to use the recycle bin.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  recycle_instances.[N].instance_id
    string    **Definition**
    Instance ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].status
    string    **Definition**
    Instance status.
    **Constraints**
    N/A
    **Range**
    [For details, see [Instance Status](hrm-api-0010.xml).](tag:hws,hws_hk,ctc,hws_eu,ocb,g42,hk_g42,tm,sbc,hk_sbc,cmcc,hk_tm,dt,cmcc,ax,srg)[ For details, see [Instance Status](kafka-api-180514012.xml).](tag:hcs,fcs)
    **Default Value**
    N/A
  recycle_instances.[N].name
    string    **Definition**
    Instance name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].engine
    string    **Definition**
    Message engine.
    **Constraints**
    N/A
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
    **Default Value**
    N/A
  recycle_instances.[N].in_recycle_time
    integer    **Definition**
    Recycle time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].save_time
    integer    **Definition**
    Retention period.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
    **Range**
    1–7
  recycle_instances.[N].auto_delete_time
    integer    **Definition**
    Automatic deletion time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].cost_per_hour
    number    **Definition**
    Hourly fee.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].error_message
    string    **Definition**
    Error message.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  recycle_instances.[N].product_id
    string    **Definition**
    Product ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_use_recycle": "true,",
  "recycle_instances": [],
  "retention_days": "2,"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
