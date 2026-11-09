# UpdateResourceTags

Updating Resource Tags.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/script/{{resource_type}}/{{resource_id}}/tags/update`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type:
    - coc:script
  --tags.[N].key
    optional    string    body    Indicates the key of the tag.
  --tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateResourceTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateResourceTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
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
hcloud COC UpdateResourceTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    The script ID returned by the system for updating the resource label specified in the script.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "SC2023102521xxxxxxxxxx"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
