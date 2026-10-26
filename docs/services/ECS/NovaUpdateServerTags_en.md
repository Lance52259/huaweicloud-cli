# NovaUpdateServerTags

This API is used to add tags to an ECS.

You are required to use the HTTP header X-OpenStack-Nova-API-Version: 2.26 to specify the microversion on the client.

- Service: ECS (ECS)
- API Version: v2
- Request: `PUT /v2.1/{{project_id}}/servers/{{server_id}}/tags`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --OpenStack-API-Version
    optional    string    header    API with a microversion
  --server_id
    required    string    path    Specifies the ECS ID.
  --tags.[N]
    required    array<string>    body    Specifies ECS tags.
    
    A maximum of 50 tags can be configured, and each tag can contain up to 80 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ECS NovaUpdateServerTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ECS NovaUpdateServerTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ECS NovaUpdateServerTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  tags.[N]
    array<string>    Specifies ECS tags.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tags": [
    "baz",
    "foo",
    "qux"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
