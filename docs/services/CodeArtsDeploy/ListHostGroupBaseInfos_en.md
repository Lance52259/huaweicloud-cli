# ListHostGroupBaseInfos

This API is used to query the basic environment information list of an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{application_id}}/host-groups/base/infos`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_id
    required    string    path    Application ID
  --project_uuid
    required    string    query    Project ID
  --name
    optional    string    query    Search by host cluster name
  --os
    optional    string    query    Operating system: Windows or Linux
  --page_index
    optional    integer    query    Page number
  --page_size
    optional    integer    query    Number of records on each page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "name": "value",
    "os": "value",
    "page_index": 1,
    "page_size": 1,
    "project_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  total
    integer    Total quantity
  result.[N].name
    string    Environment name
  result.[N].os
    string    Operating system: Windows or Linux
  result.[N].uuid
    string    Environment ID
  result.[N].group_id
    string    Host cluster ID
  result.[N].host_count
    integer    Number of hosts in an environment
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "group_id": "c51d2173c541496c9561f77ccdacf13e",
      "host_count": 0,
      "name": "TestEnv",
      "os": "linux",
      "uuid": "c51d2173c541496c9561f77ccdacf13e"
    }
  ],
  "status": "success",
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
