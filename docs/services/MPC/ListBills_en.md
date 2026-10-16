# ListBills

## Typical Scenarios ##

## Functions ##

## Constraints ##


- Service: MPC (MPC)
- API Version: v1
- Request: `GET /v1.0/bills/statistics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Project_Id
    optional    string    header    Project ID. This parameter is mandatory when AK/SK-based authentication is used. It is same as the project ID in path parameters.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory when AK/SK-based authentication is used.
  --end_time
    required    string    query    -
  --resource_type
    required    string    query    -
  --start_time
    required    string    query    -
  --limit
    optional    string    query    -
  --start
    optional    string    query    -
```

## Examples

1. Run `hcloud MPC ListBills --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MPC ListBills --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "end_time": "value",
    "limit": "value",
    "resource_type": "value",
    "start": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud MPC ListBills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bills.[N].project_id
    string    -
  bills.[N].resource_id
    string    -
  bills.[N].resource_spec_code
    string    -
  bills.[N].resource_type
    string    -
  bills.[N].accumulate_factor_name
    string    -
  bills.[N].accumulate_factor_value
    string    -
  is_truncated
    integer    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bills": [
    {
      "accumulate_factor_name": "string",
      "accumulate_factor_value": "string",
      "project_id": "string",
      "resource_id": "string",
      "resource_spec_code": "string",
      "resource_type": "string"
    }
  ],
  "is_truncated": 0
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
