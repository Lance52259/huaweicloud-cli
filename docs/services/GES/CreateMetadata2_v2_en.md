# CreateMetadata2

Add a metadata file.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/metadatas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --description
    required    string    body    Metadata description
  --is_overwrite
    required    boolean    body    Whether to overwrite the file.
  --metadata_path
    required    string    body    Path for storing the metadata
  --name
    required    string    body    Metadata name, which contains 1 to 64 characters consisting of only letters, digits, and underscores (_)
  --ges_metadata.labels.[N].name
    optional    string    body    Name of a label
  --ges_metadata.labels.[N].properties.[N].{*}
    optional    string    body    Label property map
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GES CreateMetadata2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GES CreateMetadata2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "ges_metadata": {
      "labels": [
        {
          "name": "string",
          "properties": [
            {
              "{*}": "value"
            }
          ]
        }
      ]
    },
    "is_overwrite": true,
    "metadata_path": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GES CreateMetadata2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Metadata ID
  name
    string    Metadata name
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "ff8080815f9a3c84015f9a438ff70001",
  "name": "movie_schema"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.2067",
  "error_msg": "The metadata file already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
