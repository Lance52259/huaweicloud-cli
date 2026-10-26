# ListFeatures

This API is used to query the statuses of all feature switches based on different parameters.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/features`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListFeatures/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListFeatures/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListFeatures/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
