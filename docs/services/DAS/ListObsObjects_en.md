# ListObsObjects

query OBS object list

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/obs/objects`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --bucket_name
    required    string    query    OBS bucket name
  --marker
    required    string    query    start object name
  --max_keys
    required    integer    query    maximum object count
  --prefix
    required    string    query    Object prefix
```

## Examples

1. Run `hcloud DAS ListObsObjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListObsObjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "bucket_name": "value",
    "marker": "value",
    "max_keys": 1,
    "prefix": "value"
  }
}
```

```bash
hcloud DAS ListObsObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  bucket_name
    string    bucket name
  marker
    string    current page marker
  next_marker
    string    next page marker
  common_prefixes.[N]
    array<string>    folder list
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
