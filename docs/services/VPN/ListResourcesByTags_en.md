# ListResourcesByTags

This API is used to query resource instances by tag.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/{{resource_type}}/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_type
    required    string    path    Specifies the resource type.
  --limit
    optional    string    query    limit
  --offset
    optional    string    query    offset
  --matches.[N].key
    optional    string    body    Specifies the key of match.
  --matches.[N].value
    optional    string    body    Specifies the value of match.
  --tags.[N].key
    optional    string    body    Specifies the key of tag.
  --tags.[N].values.[N]
    optional    array<string>    body    Specifies the value of tag.
  --without_any_tag
    optional    boolean    body    When this field is set to true, it queries all resources without tags and ignores the 'tags' field. When this field is set to false or not provided, this condition does not take effect, and all resources are returned or filtered based on conditions like 'tags' and 'matches'.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ListResourcesByTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ListResourcesByTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN ListResourcesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources
    array    Specifies the resource list.
  resources.resource_detail
    object    Specifies the detail of resource.
  resources.resource_id
    string    Specifies the ID of resource.
  resources.resource_name
    string    Specifies the name of resource.
  resources.tags
    array    Specifies the tags of resource.
  resources.tags.key
    string    Specifies a tag key.
  resources.tags.value
    string    Specifies a tag value.
  total_count
    integer    Specifies the total count.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": {},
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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
