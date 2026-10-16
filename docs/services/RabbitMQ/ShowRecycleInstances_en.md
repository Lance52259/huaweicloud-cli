# ShowRecycleInstances

This API is used to query the recycle bin instance list.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/recycle`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud RabbitMQ ShowRecycleInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  retention_days
    integer    **Definition**
    Retention days.
    **Range**
    1–7
  default_use_recycle
    boolean    **Definition**
    Whether to use the recycle bin.
    **Range**
    - **true**: Yes
    - **false**: No
  recycle_instances.[N].instance_id
    string    **Definition**
    Instance ID.
    **Range**
    N/A
  recycle_instances.[N].status
    string    **Definition**
    Instance status.
    **Range**
    [For details, see [Instance Status](rabbitmq-api-180514012.xml).](tag:hws,hws_eu,hws_hk,cmcc,ctc,sbc,hk_sbc,g42,hk_g42,tm,hk_tm,ax)[ For details, see [Instance Status](kafka-api-180514012.xml).](tag:hcs)
  recycle_instances.[N].name
    string    **Definition**
    Instance name.
    **Range**
    N/A
  recycle_instances.[N].engine
    string    **Definition**
    Message engine.
    **Range**
    - **rocketmq**: RocketMQ message engine.
    - **reliability**: RocketMQ message engine alias.
  recycle_instances.[N].in_recycle_time
    integer    **Definition**
    Recycle time.
    **Range**
    N/A
  recycle_instances.[N].save_time
    integer    **Definition**
    Retention period.
    **Range**
    1–7
  recycle_instances.[N].auto_delete_time
    integer    **Definition**
    Automatic deletion time.
    **Range**
    N/A
  recycle_instances.[N].cost_per_hour
    number    **Definition**
    Hourly fee.
    **Range**
    N/A
  recycle_instances.[N].error_message
    string    **Definition**
    Error message.
    **Range**
    N/A
  recycle_instances.[N].product_id
    string    **Definition**
    Product ID.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "default_use_recycle": true,
  "recycle_instances": [
    {
      "auto_delete_time": 1763623561139,
      "cost_per_hour": 0,
      "engine": "rabbitmq",
      "error_message": null,
      "in_recycle_time": 1763450761139,
      "instance_id": "9b6b7173-d1d8-4604-86a8-43b732715a03",
      "name": "rabbitmq_test",
      "product_id": "c6.4u8g.cluster",
      "save_time": 2,
      "status": "ERROR"
    }
  ],
  "retention_days": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
