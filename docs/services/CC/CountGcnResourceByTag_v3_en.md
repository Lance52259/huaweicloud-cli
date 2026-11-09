# CountGcnResourceByTag

This API is used to query the number of central networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/gcn/resource-instances/count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --matches.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --matches.[N].value
    optional    string    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --sys_tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --tags.[N].key
    optional    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value. The value can contain a maximum of 255 Unicode characters, including letters, digits, hyphens (-), underscores (_), and periods (.).
  --without_any_tag
    optional    boolean    body    Excluded tag. If this parameter is set to **true**, all resources without tags are queried. In this case, the **tags** parameter is ignored.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC CountGcnResourceByTag/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC CountGcnResourceByTag/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "key",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "key",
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
hcloud CC CountGcnResourceByTag/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    The number of central networks in the list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
