# UpdateGaussMySqlQuotas

This API is used to modify the resource quota of a specified enterprise project.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/quotas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --quota_list.[N].enterprise_project_id
    required    string    body    Enterprise project ID.
  --quota_list.[N].instance_quota
    optional    integer    body    Instance quantity quota. Value range: **0**–**100000** (If there are already instances created, this parameter value must be greater than the number of existing instances.)
  --quota_list.[N].ram_quota
    optional    integer    body    Memory quota in GB. Value range: **0**-**2147483646** (If there are already instances created, this parameter value must be greater than the used memory size.)
  --quota_list.[N].vcpus_quota
    optional    integer    body    vCPUs quota. Value range: **0**-**2147483646**. (If there are already instances created, this parameter value must be greater than the number of used vCPUs.)
```

## Examples

1. Run `hcloud GaussDB UpdateGaussMySqlQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "quota_list": [
      {
        "enterprise_project_id": "value",
        "instance_quota": 1,
        "ram_quota": 1,
        "vcpus_quota": 1
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quota_list.[N].enterprise_project_id
    string    Enterprise project ID.
  quota_list.[N].instance_quota
    integer    Instance quantity quota. Value range: **0**–**100000** (If there are already instances created, this parameter value must be greater than the number of existing instances.)
  quota_list.[N].vcpus_quota
    integer    vCPUs quota. Value range: **0**-**2147483646**. (If there are already instances created, this parameter value must be greater than the number of used vCPUs.)
  quota_list.[N].ram_quota
    integer    Memory quota in GB. Value range: **0**-**2147483646** (If there are already instances created, this parameter value must be greater than the used memory size.)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_list": [
    {
      "enterprise_project_id": "0",
      "instance_quota": 20,
      "ram_quota": 40,
      "vcpus_quota": 20
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
