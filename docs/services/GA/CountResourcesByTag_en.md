# CountResourcesByTag

This API is used to query the number of resources by tag.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/{{resource_type}}/resource-instances/count`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type
    required    string    path    Resource type. Value range:
    - **ga-accelerators**: Global accelerators
    - **ga-listeners**: Listeners
  --matches.[N].key
    optional    string    body    The key for matching a resource instance.
    Range:
    **resource_name**: Resource name
  --matches.[N].value
    optional    string    body    The value for matching a resource instance.
  --tags.[N].key
    optional    string    body    The tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    The tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CountResourcesByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CountResourcesByTag --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "name"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CountResourcesByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Specifies the total number of resources.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
  "total_count": 10
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
