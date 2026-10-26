# ListCesDimsInfo

Added the API for querying dimension configurations.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/ott/dims-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --namespace
    required    string    query    Namespace, such as SYS.LIVE, is consistent with the namespace used by the service when reporting metrics.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListCesDimsInfo/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListCesDimsInfo/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListCesDimsInfo/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  query.medialive_mpc.params.[N]
    array<string>    Query parameter
  query.medialive_mpc.display.id.zh-cn
    string    Chinese name
  query.medialive_mpc.display.id.en-us
    string    English name
  query.pipeline.params.[N]
    array<string>    Query parameter
  query.pipeline.display.id.zh-cn
    string    Chinese name
  query.pipeline.display.id.en-us
    string    English name
  query.audio.params.[N]
    array<string>    Query parameter
  query.audio.display.id.zh-cn
    string    Chinese name
  query.audio.display.id.en-us
    string    English name
  query.medialive_cdn.params.[N]
    array<string>    Query parameter
  query.medialive_cdn.display.id.zh-cn
    string    Chinese name
  query.medialive_cdn.display.id.en-us
    string    English name
  query.medialive_package.params.[N]
    array<string>    Query parameter
  query.medialive_package.display.id.zh-cn
    string    Chinese name
  query.medialive_package.display.id.en-us
    string    English name
  query.medialive_connect.params.[N]
    array<string>    Query parameter
  query.medialive_connect.display.id.zh-cn
    string    Chinese name
  query.medialive_connect.display.id.en-us
    string    English name
  query.medialive_tailor.params.[N]
    array<string>    Query parameter
  query.medialive_tailor.display.id.zh-cn
    string    Chinese name
  query.medialive_tailor.display.id.en-us
    string    English name
  query.region.params.[N]
    array<string>    Query parameter
  query.region.display.id.zh-cn
    string    Chinese name
  query.region.display.id.en-us
    string    English name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "query": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
