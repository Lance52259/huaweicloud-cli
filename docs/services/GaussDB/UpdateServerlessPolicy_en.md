# UpdateServerlessPolicy

This API is used to set a policy for a serverless instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/serverless/policy`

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
  --max_vcpus
    required    integer    body    Maximum number of vCPUs for a single node. The value range can be obtained from the API [Querying Database Specifications] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
  --min_vcpus
    required    integer    body    Minimum number of vCPUs for a single node. The value range can be obtained from the API [Querying Database Specifications] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ShowGaussMySqlFlavors.html).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateServerlessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateServerlessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "max_vcpus": 1,
    "min_vcpus": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB UpdateServerlessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
