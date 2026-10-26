# ShowGaussMySqlQuotas

This API is used to obtain the resource quota of a specified enterprise project.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --enterprise_project_name
    optional    string    query    Name of an enterprise project.
  --limit
    optional    string    query    Number of records to be queried. The default value is **10**. The value must be a positive integer. The minimum value is **1** and the maximum value is **100**.
  --offset
    optional    string    query    Index offset. If **offset** is set to **N**, the resource query starts from the N+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value must be a positive integer. 
    Value range: **0** to **10000**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  quota_list.[N].enterprise_project_id
    string    Enterprise project ID.
  quota_list.[N].enterprise_project_name
    string    Name of an enterprise project.
  quota_list.[N].instance_quota
    integer    DB instance quantity quota.
  quota_list.[N].vcpus_quota
    integer    vCPU quota.
  quota_list.[N].ram_quota
    integer    Memory quota in GB.
  quota_list.[N].availability_instance_quota
    integer    Remaining quota of DB instances.
  quota_list.[N].availability_vcpus_quota
    integer    Remaining quota of vCPUs.
  quota_list.[N].availability_ram_quota
    integer    Remaining memory quota.
  total_count
    integer    Number of quota records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quota_list": [
    {
      "availability_instance_quota": 1,
      "availability_ram_quota": 8,
      "availability_vcpus_quota": 4,
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "instance_quota": 20,
      "ram_quota": 40,
      "vcpus_quota": 20
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
