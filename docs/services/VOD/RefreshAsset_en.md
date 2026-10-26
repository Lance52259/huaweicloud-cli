# RefreshAsset

The CDN cache of media assets in the completed, deleted, or published status can be updated by the specified asset ID or URL to force the cached resources on CDN PoPs to expire.
When a user accesses CDN the next time, the latest resource is pulled from the origin server, returned to the user, and cached on CDN PoPs.
One tenant can update a maximum of 1,000 media assets per day.


- Service: VOD (VOD)
- API Version: v1
- Request: `POST /v1/{{project_id}}/asset/refresh`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --asset_id_list.[N]
    optional    array<string>    body    ID list of media assets in the completed, deleted, or published status. A maximum of 10 media asset IDs can be updated at a time.
  --urls.[N]
    optional    array<string>    body    Streaming URL list of media assets in the completed, deleted, or published status.
    A maximum of 10 media asset URLs can be updated at a time.
    One single URL can contain up to 10,240 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD RefreshAsset --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD RefreshAsset --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asset_id_list": [
      {}
    ],
    "urls": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VOD RefreshAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  task_id
    string    Update task ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "task_id": "5199337c31c8e4622f1590735b13a263"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
