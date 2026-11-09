# SaveBrowsingHistory

This API is used to save user access records.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/browsing-history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --action
    required    string    body    User page access action. **in**: Access a page. **out**: Exit a page.
  --path
    required    string    body    Path.
  --id
    optional    string    body    Access record ID. This parameter is carried only if **type** is set to **out**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS SaveBrowsingHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS SaveBrowsingHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "string",
    "id": "string",
    "path": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS SaveBrowsingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    UUID, which is returned only when the request type is in.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "855dd9e1-d1a0-4aa7-8c02-1c11428711d2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
