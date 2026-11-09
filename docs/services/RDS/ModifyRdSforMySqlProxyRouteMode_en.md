# ModifyRdSforMySqlProxyRouteMode

Changing the Routing Policy of a Proxy Instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/route-mode`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "master_weight": 1,
    "readonly_instances": [
      {
        "instance_id": "ba0fd7c13cca4655820e0f858d5d467bin01",
        "weight": 1
      }
    ],
    "route_mode": 0
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ModifyRdSforMySqlProxyRouteMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
