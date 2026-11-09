# SearchResourceShareCountByTags

This API is used to query the number of resource shares by tag.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/resource-instances/count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --matches.[N].key
    optional    string    body    Key. Currently, only **resource_name** is supported. Other **key** values will be available later.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 characters.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].values.[N]
    optional    array<string>    body    List of values for the tag key.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM SearchResourceShareCountByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM SearchResourceShareCountByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM SearchResourceShareCountByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
