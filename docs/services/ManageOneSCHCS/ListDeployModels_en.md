# ListDeployModels

Query enabled models.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/workorder/v3.0/models/deploylist`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --app_id
    optional    string    query    Application ID.
  --is_default
    optional    string    query    Whether a model is preset. The value 1 indicates that model is preset, and the value 0 indicates model is not preset.
  --last_procdef_id
    optional    string    query    ID of the current process definition.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --model_name
    optional    string    query    Model name.
  --model_type_id
    optional    string    query    Model type id
  --source
    optional    string    query    source, workorder
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 999999999.The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListDeployModels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListDeployModels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "app_id": "value",
    "is_default": "value",
    "last_procdef_id": "value",
    "limit": "value",
    "model_name": "value",
    "model_type_id": "value",
    "source": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListDeployModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "deploy_models": [
    {
      "def_version": 1,
      "deplogyment_id": "sdfsf",
      "id": "sdfs89sdffj232-sdf-sfsdf",
      "model_type_id": "sd",
      "organization_id": "xsdfs",
      "proc_def_id": "sfsdf-sdf-232-sdfss"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
