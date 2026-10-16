# ListFlows

Queries flows.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/flows`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Access-Control-Allow-External
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-External** must be carried to access the service.
  --Access-Control-Allow-Internal
    optional    string    header    Service authentication token. If authentication is enabled for a service, **Access-Control-Allow-Internal** must be carried to access the service.
  --X-Project-Id
    optional    string    header    Project ID. This parameter is mandatory for AK/SK authentication.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --limit
    optional    integer    query    Number of records on each page
    
    Value range: [1, 100]
    
    Default value: 10
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

1. Run `hcloud Live ListFlows/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListFlows/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Live ListFlows/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number
  flows.[N].name
    string    Flow name
  flows.[N].region
    string    Region
  flows.[N].flow_id
    string    Flow ID
  flows.[N].status
    string    Status
  flows.[N].description
    string    Description
  flows.[N].protocol
    string    Protocol
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flows": [
    {
      "description": "test",
      "flow_id": "fcbc63d1-06d8-47ba-8fd9-cd0096b72f6d",
      "name": "test",
      "protocol": "srt-caller",
      "region": "cn-north-5",
      "status": "STANDBY"
    }
  ],
  "total": 8
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request parameters is invalid"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
