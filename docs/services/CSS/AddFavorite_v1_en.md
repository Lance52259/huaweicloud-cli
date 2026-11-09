# AddFavorite

This API is used to add a custom template.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/favorite`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster where a custom template is to be added.
  --name
    required    string    body    Configuration file name. 4 to 32 characters, can only contain numbers, letters, underscores and underscores, and must start with a letter.
  --template.templateName
    required    string    body    Template name.
  --template.desc
    optional    string    body    Template description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS AddFavorite/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS AddFavorite/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "conf1",
    "template": {
      "desc": "Custom",
      "templateName": "template1"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS AddFavorite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
