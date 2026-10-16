# ModifyRdSforMySqlProxyRouteMode

Changing the Routing Policy of a Proxy Instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/route-mode`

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
  --proxy_id
    required    string    path    Proxy instance ID, which is compliant with the UUID format.
  --master_weight
    required    integer    body    Read weight of the master DB instance.
        - When route_mode is set to 0 (weight mode), the value of this parameter ranges from 0 to 1000.
        - When route_mode is set to 1 or 2 (balance mode), this parameter is invalid.
  --readonly_instances.[N].instance_id
    required    string    body    Instance ID.
  --readonly_instances.[N].weight
    required    integer    body    Weight assigned to the node.
  --route_mode
    required    integer    body    Routing mode of the database proxy
    Value:
        0: Weight mode.
        1: Balance mode(Master not accept read requests.).
        2: Balance mode(Master accept read requests.).
    
        - To use the load balancing mode, contact the customer service.
```

## Examples

1. Run `hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "master_weight": 1,
    "readonly_instances": [
      {
        "instance_id": "value",
        "weight": 1
      }
    ],
    "route_mode": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
