# UpdatePredefineTags

This API is used to modifying a predefined tag. 

- Service: TMS (TMS)
- API Version: v1
- Request: `PUT /v1.0/predefine_tags`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --new_tag.key
    required    string    body    Specifies the tag key. A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --new_tag.value
    required    string    body    Specifies the tag value. A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
  --old_tag.key
    required    string    body    Specifies the tag key. A tag key can contain a maximum of 36 characters, Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --old_tag.value
    required    string    body    Specifies the tag value. A tag value can contain a maximum of 43 characters and can be an empty string. Only letters, digits, periods (.), hyphens (-), and underscores (_) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud TMS UpdatePredefineTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS UpdatePredefineTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "new_tag": {
      "key": "string",
      "value": "string"
    },
    "old_tag": {
      "key": "string",
      "value": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud TMS UpdatePredefineTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
