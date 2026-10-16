# ListHostGroupBaseInfos

This API is used to query the basic environment information list of an application.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `GET /v1/applications/{{application_id}}/host-groups/base/infos`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
