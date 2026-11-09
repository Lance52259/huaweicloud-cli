# CreateTags

This API is used to add tags to a resource.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/{{resource_type}}/{{resource_id}}/tags/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    path    Specifies the resource ID.
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
  --tags.[N].key
    required    string    body    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  --tags.[N].value
    required    string    body    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "tags": [
      {
        "key": "key1",
        "value": "value1"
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
hcloud GA CreateTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 204)

```json
{
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
