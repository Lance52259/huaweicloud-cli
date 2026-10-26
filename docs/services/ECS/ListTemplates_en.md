# ListTemplates

Filter and query the information about the startup template from the database based on user request conditions.

- Service: ECS (ECS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/launch-templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --launch_template_id
    optional    array<string>    query    template ID
  --limit
    optional    integer    query    max number of resources to return
  --marker
    optional    string    query    next page resource index id
  --name
    optional    array<string>    query    template name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS ListTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS ListTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "launch_template_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  launch_templates.[N].id
    string    Template ID
  launch_templates.[N].name
    string    Template name
  launch_templates.[N].description
    string    Template description
  launch_templates.[N].created_at
    string    Creation time
  launch_templates.[N].updated_at
    string    Update time
  launch_templates.[N].default_version
    integer    Template default version number
  launch_templates.[N].latest_version
    integer    Template latest version number
  page_info.next_marker
    string    -
  page_info.previous_marker
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "launch_templates": [
    {
      "created_at": "XXXXX-XX-XX",
      "default_version": 2,
      "description": "this template is used for XXXXXX",
      "id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "latest_version": 3,
      "name": "my-template",
      "updated_at": "XXXXX-XX-XX"
    }
  ],
  "page_info": {
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
