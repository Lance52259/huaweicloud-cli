# CreateDedicatedHost

This API is used to allocate one or more DeHs and set required parameters, such as the flavor, AZ, and quantity.

- Service: DeH (DeH)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/dedicated-hosts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    body    -
  --host_type
    required    string    body    -
  --name
    required    string    body    -
  --quantity
    required    integer    body    -
  --auto_placement
    optional    string    body    -
  --extend_param.charging_mode
    optional    string    body    -
  --extend_param.enterprise_project_id
    optional    string    body    -
  --extend_param.is_auto_pay
    optional    boolean    body    -
  --extend_param.is_auto_renew
    optional    boolean    body    -
  --extend_param.period_num
    optional    integer    body    -
  --extend_param.period_type
    optional    string    body    -
  --tags.[N].key
    optional    string    body    -
  --tags.[N].value
    optional    string    body    -
```

## Examples

1. Run `hcloud DeH CreateDedicatedHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DeH CreateDedicatedHost --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_placement": "value",
    "availability_zone": "value",
    "extend_param": {
      "charging_mode": "value",
      "enterprise_project_id": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "host_type": "value",
    "name": "value",
    "quantity": 1,
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DeH CreateDedicatedHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  job_id
    string    -
  order_id
    string    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "jobId": "ff80808294ede1ae0194ee0cfbe30004"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
