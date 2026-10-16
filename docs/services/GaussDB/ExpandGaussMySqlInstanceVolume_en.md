# ExpandGaussMySqlInstanceVolume

This API is used to scale up storage of a yearly/monthly instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/volume/extend`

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
    required    string    path    Instance ID, which is compliant with the UUID format.
  --size
    required    integer    body    Storage space after scale-up. The initial minimum storage of a yearly/monthly instance is 10 GB. The new storage must be a multiple of 10 and greater than the used storage. The maximum storage is 128,000 GB.
    
    Value:
    The storage must be at least 20 GB during scale-up.
    The storage must be at least 10 GB during scale-down.
  --is_auto_pay
    optional    string    body    Whether the order will be automatically paid.
    
    - **true** (default value): The order will be automatically paid.
    - **false**: The order will be manually paid.
```

## Examples

1. Run `hcloud GaussDB ExpandGaussMySqlInstanceVolume --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ExpandGaussMySqlInstanceVolume --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "is_auto_pay": "value",
    "size": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB ExpandGaussMySqlInstanceVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  size
    integer    Storage space after scaling.
  order_id
    string    Order ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "order_id": "CS2001221129LVGUU",
  "size": 50
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
