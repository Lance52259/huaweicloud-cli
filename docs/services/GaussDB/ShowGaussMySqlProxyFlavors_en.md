# ShowGaussMySqlProxyFlavors

This API is used to query database proxy specifications.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/proxy/flavors`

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
    required    string    path    Instance ID.
  --proxy_id
    optional    string    query    Proxy instance ID. This parameter is required in specification change scenarios to filter out target specifications that cannot be changed to.
  --query_type
    optional    string    query    Scenario to be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "proxy_id": "value",
    "query_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowGaussMySqlProxyFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  proxy_flavor_groups.[N].group_type
    string    Specification group type. The value can be **arm** or **x86**.
  proxy_flavor_groups.[N].proxy_flavors.[N].vcpus
    string    Number of vCPUs. For example, **1** indicates 1 vCPU.
  proxy_flavor_groups.[N].proxy_flavors.[N].ram
    string    Memory size in GB.
  proxy_flavor_groups.[N].proxy_flavors.[N].db_type
    string    Database type.
  proxy_flavor_groups.[N].proxy_flavors.[N].id
    string    Proxy specification ID.
  proxy_flavor_groups.[N].proxy_flavors.[N].spec_code
    string    Proxy specification code.
  proxy_flavor_groups.[N].proxy_flavors.[N].az_status
    object    **key** indicates the AZ ID, and **value** indicates the specification status in the AZ.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "proxy_flavor_groups": {
    "group_type": "X86",
    "proxy_flavors": {
      "az_status": {
        "az1": "normal"
      },
      "db_type": "Proxy",
      "id": "19be4c5d-d363-3342-bdbc-0dd9dbf7fafe",
      "ram": 4,
      "spec_code": "gaussdb.proxy.large.x86.2",
      "vcpus": 2
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
