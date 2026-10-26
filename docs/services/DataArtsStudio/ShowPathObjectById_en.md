# ShowPathObjectById

Obtains a path object based on the directory ID.
Obtains the path information of each layer from the root directory to the current directory based on the directory ID.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/servicecatalogs/{{catalog_id}}/layerpaths`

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
  --catalog_id
    required    string    path    Catalog ID
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowPathObjectById --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowPathObjectById --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "catalog_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowPathObjectById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  paths.[N].catalog_id
    string    Catalog ID
  paths.[N].name
    string    Path name
  paths.[N].order
    integer    Path level
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "paths": [
    {
      "catalog_id": "2847131b4d5a26c5bd4bfd9d8f63f577",
      "name": "/demo",
      "order": 3
    },
    {
      "catalog_id": "3847131b4d565657g435536568f635342",
      "name": "/demo2",
      "order": 2
    },
    {
      "catalog_id": "450aa37131b4d5a26c5bcfd9d8f63j653",
      "name": "/demo1",
      "order": 1
    },
    {
      "catalog_id": "0",
      "name": "/",
      "order": 0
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
