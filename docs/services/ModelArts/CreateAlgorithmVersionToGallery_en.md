# CreateAlgorithmVersionToGallery

This API is used to create and publish algorithms in algorithm management.
This API is used when you have developed an algorithm and want to publish it as a reusable algorithm asset. Before using this API, ensure that you have logged in and have the permission to create and publish algorithms. After the creation and publishing, the system generates an algorithm and adds it to the algorithm asset list. You can manage and call the algorithm using its ID. If you do not have the required permission, the algorithm asset information is incomplete, or an algorithm asset with the same name already exists, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/gallery-algorithm-publication`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --algorithm.id
    optional    string    body    **Definition**: Algorithm ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --content_id
    optional    string    body    **Definition**: Asset ID.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --content_info.desc
    optional    string    body    **Definition**: description.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --content_info.version_num
    optional    string    body    **Definition**: Number of versions.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateAlgorithmVersionToGallery --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateAlgorithmVersionToGallery --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "algorithm": {
      "id": "string"
    },
    "content_id": "string",
    "content_info": {
      "desc": "string",
      "version_num": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateAlgorithmVersionToGallery --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  content_id
    string    **Definition**: Asset ID.
    **Range**: N/A
  version_id
    string    **Definition**: Version ID.
    **Range**: N/A
  version_num
    string    **Definition**: Number of versions.
    **Range**: N/A
  content_uri
    string    **Definition**: Asset URI.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "content_id": "86c3cceb-8693-434c-853a-2a610c49xxxx",
  "content_uri": "",
  "version_id": "version-003",
  "version_num": "1.0.0"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
