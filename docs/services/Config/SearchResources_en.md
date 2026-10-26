# SearchResources

Returns a list of Resources

- Service: Config (Config)
- API Version: v1
- Request: `POST /v1/resource-manager/domains/{{domain_id}}/resources/search`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --type
    required    string    body    Specifies the resource type.
  --ep_id.[N]
    optional    array<string>    body    Specifies the list of enterprise project IDs.
  --limit
    optional    integer    body    Specifies the limit.
  --marker
    optional    string    body    Specifies the pagination parameter.
  --name.[N]
    optional    array<string>    body    Specifies the resource name list.
  --project_id.[N]
    optional    array<string>    body    Specifies the project ID list.
  --properties.[N].field
    optional    string    body    Specified the search field.
  --properties.[N].value.[N]
    optional    array<string>    body    Specifies the search value list.
  --region_id.[N]
    optional    array<string>    body    Specifies the region ID list.
  --tags.[N].key
    optional    string    body    Specifies the tag key.
  --tags.[N].value.[N]
    optional    array<string>    body    Specifies the tag value list.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config SearchResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config SearchResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ep_id": [
      {}
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      {}
    ],
    "project_id": [
      {}
    ],
    "properties": [
      {
        "field": "value",
        "value": [
          {}
        ]
      }
    ],
    "region_id": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": [
          {}
        ]
      }
    ],
    "type": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config SearchResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
  resources
    array    Specifies the resource list.
  resources.checksum
    string    Specifies the resource checksum.
  resources.created
    string    Specifies the time when the resource is created.
  resources.ep_id
    string    Specifies the enterprise project ID.
  resources.ep_name
    string    Specifies the enterprise project name.
  resources.id
    string    Specifies the resource ID.
  resources.name
    string    Specifies the resource name.
  resources.project_id
    string    Specifies the project ID in OpenStack.
  resources.project_name
    string    Specifies the project name in OpenStack.
  resources.properties
    object    Specifies the resource properties.
  resources.properties.{*}
    object    Specifies the additional properties of the resource.
  resources.provider
    string    Specifies the provider name.
  resources.provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  resources.region_id
    string    Specifies the region ID.
  resources.tags
    object    Specifies the resource tag.
  resources.tags.{*}
    string    -
  resources.type
    string    Specifies the resource type.
  resources.updated
    string    Specifies the time when the resource is updated.
  resources.state
    string    Resource state. The value can be normal or deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "resources": [
    {
      "checksum": "string",
      "created": "string",
      "ep_id": "string",
      "ep_name": "string",
      "id": "string",
      "name": "string",
      "project_id": "string",
      "project_name": "string",
      "properties": {
        "{*}": {}
      },
      "provider": "string",
      "provisioning_state": "string",
      "region_id": "string",
      "state": "string",
      "tags": {
        "{*}": "string"
      },
      "type": "string",
      "updated": "string"
    }
  ]
}
```
### Error response example (HTTP 400)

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
