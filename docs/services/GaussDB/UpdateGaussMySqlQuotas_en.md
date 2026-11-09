# UpdateGaussMySqlQuotas

This API is used to modify the resource quota of a specified enterprise project.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateGaussMySqlQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "quota_list": [
      {
        "enterprise_project_id": "string",
        "instance_quota": 0,
        "ram_quota": 0,
        "vcpus_quota": 0
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UpdateGaussMySqlQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
