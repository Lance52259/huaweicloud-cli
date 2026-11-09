# ShowQuotas

This API is used to query the usage of resources, for example, how many connections and virtual interfaces have been created.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/quotas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    optional    array    query    Specifies resource quotas.
    
    - **physicalConnect**: connection quota and used quota
    - **virtualInterface**: virtual-interface quota and used quota
    - [**connectGateway**: connect gateway quota and used quota](tag:hws)
    - [**geip**: global EIP quota and used quota](tag:hws)
    - [**globalDcGateway**: global DC gateway quota and used quota](tag:hws,hws_hk)
    - [**peerLinkPerGdgw**: peer link quota for a global DC gateway and used quota](tag:hws,hws_hk)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ShowQuotas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ShowQuotas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "type": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ShowQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  quotas.resources.[N].type
    string    Specifies the quota type.
  quotas.resources.[N].quota
    integer    Specifies the available quota. The value **-1** indicates that there is no quota limit.
  quotas.resources.[N].used
    integer    Specifies the used quotas.
  quotas.resources.[N].unit
    string    Specifies the measurement unit of resource usage.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 300,
        "type": "physicalConnect",
        "used": 60
      }
    ]
  },
  "request_id": "7e41b3413985e7a1de1701fe09cc05c9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
