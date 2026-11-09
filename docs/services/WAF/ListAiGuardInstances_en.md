# ListAiGuardInstances

CES callback interface to query the instance list under WAF AI Guard.
- Query instances by namespace and dim_name
- Check mode returns demo data
- Supports filtering and pagination


- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/aiguard/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim_name
    required    string    body    Dimension name
  --namespace
    required    string    body    Namespace
  --check
    optional    boolean    body    Whether check mode
  --filter_params.[N].dim_key
    optional    string    body    Dimension key
  --filter_params.[N].dim_value
    optional    string    body    Dimension value
  --filter_params.[N].sub_filter_params.name
    optional    string    body    Name
  --limit
    optional    integer    body    Limit count
  --offset
    optional    integer    body    Offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAiGuardInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAiGuardInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "check": false,
    "dim_name": "waf_aiguard_instance_id",
    "filter_params": [
      {
        "dim_key": "waf_aiguard_instance_id",
        "dim_value": "app-001",
        "sub_filter_params": {
          "name": "test-app"
        }
      }
    ],
    "limit": 100,
    "namespace": "SYS.WAF",
    "offset": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAiGuardInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].{*}.id
    string    AI application ID
  resources.[N].{*}.name
    string    AI application name
  count
    integer    Instance count
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "resources": [
    {
      "waf_aiguard_instance_id": {
        "id": "app-001",
        "name": "Test App 1"
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
