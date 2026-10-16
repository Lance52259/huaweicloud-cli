# ListRdSforMysqlProxyFlavors

Querying Proxy Instance Specifications.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/flavors`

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
  --limit
    optional    integer    query    Number of records to be queried. The default value is 10. The value must be a positive integer. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    integer    query    Index offset. If offset is set to N, the resource query starts from the N+1 piece of data. The default value is 0, indicating that the query starts from the first piece of data. The value must be a positive integer and the minimum value is 0.
```

## Examples

1. Run `hcloud RDS ListRdSforMysqlProxyFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListRdSforMysqlProxyFlavors --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud RDS ListRdSforMysqlProxyFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compute_flavor_groups": [
    {
      "compute_flavors": [
        {
          "az_status": {
            "cn-southwest-244c": "normal"
          },
          "code": "rds.proxy.large.2",
          "cpu": "2",
          "db_type": "Proxy",
          "id": "3208f282-7815-4ff8-9466-90a6fedd6b52",
          "mem": "4"
        }
      ],
      "group_type": "X86"
    }
  ]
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
