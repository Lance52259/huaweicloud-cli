# ListApicGroups

This API is used to obtain gateway groups.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/apigw/instances/{{apig_instance_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --apig_instance_id
    required    string    path    Specifies the gateway instance ID. For the shared version, the value is fixed at APIG.
  --apig_type
    required    string    query    Specifies the type of the gateway.
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListApicGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListApicGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "apig_instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "apig_type": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListApicGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  gateway_groups.[N].group_id
    string    Group ID
  gateway_groups.[N].group_name
    string    Group name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "gateway_groups": [
    {
      "group_id": "ef5a4d1dd3064702a943c2de303348e2",
      "group_name": "DEFAULT"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
