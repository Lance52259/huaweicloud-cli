# DeleteAlias

Delete an alias.

- Service: KMS (KMS)
- API Version: v2
- Request: `DELETE /v1.0/{{project_id}}/kms/aliases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --aliases.[N]
    required    array<string>    body    Alias to be deleted
  --key_id
    required    string    body    Key ID associated to the alias
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS DeleteAlias --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS DeleteAlias --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "aliases": [
      {}
    ],
    "key_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS DeleteAlias --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
