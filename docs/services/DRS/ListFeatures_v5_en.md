# ListFeatures

This API is used to query the statuses of all feature switches based on different parameters.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/features`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --site
    required    string    query    Site. The value can be one of the following:
    -hws: Huawei Cloud
  --limit
    optional    integer    query    Maximum number of records that can be returned.
  --offset
    optional    integer    query    Offset. The records after this offset will be queried.
```

## Examples

1. Run `hcloud DRS ListFeatures/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListFeatures/v5 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "site": "value"
  }
}
```

```bash
hcloud DRS ListFeatures/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  all_features.[N].name
    string    Feature name.
  all_features.[N].status
    string    Feature status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "all_features": [
    {
      "name": "drs_feature_upload_object",
      "status": "open"
    },
    {
      "name": "drs_feature_smn_no_limit",
      "status": "closed"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000009",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
