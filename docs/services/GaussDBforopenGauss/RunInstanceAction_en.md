# RunInstanceAction

This API is used to add CNs, add shards, or scale up storage.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --enlarge_volume.size
    optional    integer    body    Disk size, which must always be a multiple of (Number of shards x 40 GB). Its value ranges from (Number of shards x 40 GB) to (Number of shards x 16 TB).
  --expand_cluster.coordinators.[N].az_code
    optional    string    body    AZs to which CNs are to be added. If multiple CNs need to be added, enter the AZ where each CN is located.
    
    For details, see [Regions and Endpoints] (https://developer.huaweicloud.com/intl/en-us/endpoint).
    
    Note:
    The number of CNs of a DB instance cannot exceed twice the number of shards.
  --expand_cluster.shard.count
    optional    integer    body    Number of shards to be added.
  --is_auto_pay
    optional    string    body    Whether the order will be automatically paid after yearly/monthly instances are created. This parameter does not affect the payment mode of automatic renewal.
    
    **true**: indicates that the order will be automatically paid.
    **false**: (default value) indicates that the order is manually paid.
```

## Examples

1. Run `hcloud GaussDBforopenGauss RunInstanceAction --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss RunInstanceAction --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "enlarge_volume": {
      "size": 1
    },
    "expand_cluster": {
      "coordinators": [
        {
          "az_code": "value"
        }
      ],
      "shard": {
        "count": 1
      }
    },
    "is_auto_pay": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss RunInstanceAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Task ID. This parameter is returned only when you create a pay-per-use instance.
  order_id
    string    Order ID. This parameter is returned only when you create a yearly/monthly instance.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
