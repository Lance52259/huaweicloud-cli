# ListAppTemplates

This API is used to query application templates.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/application/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --category
    optional    string    query    Template type.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
  --maxitems
    optional    string    query    Maximum number of data records returned in a request. Max.: 500. Default: 100.
  --runtime
    optional    string    query    Template runtime.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud FunctionGraph ListAppTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListAppTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "marker": "value",
    "maxitems": "value",
    "runtime": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud FunctionGraph ListAppTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  templates.[N].id
    string    Template ID.
  templates.[N].name
    string    Template name.
  templates.[N].runtime
    string    Template runtime.
  templates.[N].category
    string    Template application scenarios.
  templates.[N].description
    string    Template description.
  templates.[N].image
    string    Template image file (Base64-encoded).
  next_marker
    integer    Next read position.
  count
    integer    Total number of application templates.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 11,
  "next_marker": 11,
  "templates": [
    {
      "category": "AI",
      "description": "AI Drawing",
      "id": "5351xxxx-xxxx-xxxx-xxxx-xxxxxxfa2d27",
      "image": "iVBORw0KGgxxxxxx",
      "name": "AI Drawing Stable-Diffusion",
      "runtime": "http"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
