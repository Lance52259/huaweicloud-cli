# UpdateTemplateGroupCollection

Modifies a transcoding template group set

- Service: VOD (VOD)
- API Version: v1
- Request: `PUT /v1.0/{{project_id}}/asset/template-collection/transcodings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Sdk-Date
    optional    string    header    Time when the request is sent. This parameter is mandatory for AK/SK authentication.
  --collection_id
    required    string    body    Template group set ID<br/>
  --description
    optional    string    body    Template group set description<br/>
  --name
    optional    string    body    Template group set name<br/>
  --template_group_list.[N]
    optional    array<string>    body    Template group list<br/>
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VOD UpdateTemplateGroupCollection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VOD UpdateTemplateGroupCollection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "collection_id": "string",
    "description": "string",
    "name": "string",
    "template_group_list": [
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
hcloud VOD UpdateTemplateGroupCollection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
