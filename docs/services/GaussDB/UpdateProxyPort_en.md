# UpdateProxyPort

This API is used to change the port of a proxy instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/port`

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
    required    string    path    Instance ID of a tenant in a project.
  --proxy_id
    required    string    path    ID of a proxy instance under a DB instance for a tenant.
  --port
    required    integer    body    New port of the proxy instance.
    
    Value range: 1025 to 65534, excluding 1033, 5342 to 5345, 12017, 20000, 20201, 20202, 33062, and 33071.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateProxyPort --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateProxyPort --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "port": 0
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
hcloud GaussDB UpdateProxyPort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the task for changing the port number of a proxy instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "********"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
