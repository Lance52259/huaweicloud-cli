# ListResourceInstances

This API is used to query the list of resource instances by resource type and tag.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/{{resource_type}}/resource-instances/filter`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_type
    required    string    path    Resource type. It can be organizations:policies, organizations:ous, organizations:accounts, or organizations:roots.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --offset
    optional    string    query    Pagination marker.
  --matches.[N].key
    optional    string    body    Key. The value can be policy, organizational-unit, or account.
  --matches.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
  --tags.[N].key
    optional    string    body    Key. Each tag key can contain a maximum of 127 Unicode characters and cannot be left blank.
  --tags.[N].values.[N]
    optional    array<string>    body    Value. Each value can contain a maximum of 255 Unicode characters. The character set is not verified.
  --without_any_tag
    optional    boolean    body    If this parameter is set to true, all resources without tags are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations ListResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListResourceInstances --skeleton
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
  },
  "path": {
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations ListResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].tags.[N].key
    string    Key. The value can be policy, organizational-unit, or account.
  resources.[N].tags.[N].value
    string    Value. Each value can contain a maximum of 255 Unicode characters.
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_id": "string",
      "resource_name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
