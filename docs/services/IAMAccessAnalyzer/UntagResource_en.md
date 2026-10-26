# UntagResource

Delete tags from the specified resource.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/{{resource_type}}/{{resource_id}}/tags/delete`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    Unique identifier of a resource
  --resource_type
    required    string    path    Resource type. Enumerated value:analyzers
  --tag_keys.[N]
    required    array<string>    body    List of tag keys to be deleted
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer UntagResource --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer UntagResource --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tag_keys": [
      {}
    ]
  },
  "path": {
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer UntagResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
