# SearchResources

Returns a list of Resources

- Service: RMS (RMS)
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
    optional    array<string>    body    Specifies the enterprise project ID.
  --limit
    optional    integer    body    Specifies the limit.
  --marker
    optional    string    body    Specifies the pagination parameter.
  --name.[N]
    optional    array<string>    body    Specifies the resource name.
  --project_id.[N]
    optional    array<string>    body    Specifies the project ID.
  --properties.[N].field
    optional    string    body    Specified the search field.
  --properties.[N].value.[N]
    optional    array<string>    body    Specifies the search value.
  --region_id.[N]
    optional    array<string>    body    Specifies the region ID.
  --tags.[N].key
    optional    string    body    Specifies the tag key.
  --tags.[N].value.[N]
    optional    array<string>    body    Specifies the tag value.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RMS SearchResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RMS SearchResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ep_id": [
      {}
    ],
    "limit": 0,
    "marker": "string",
    "name": [
      {}
    ],
    "project_id": [
      {}
    ],
    "properties": [
      {
        "field": "string",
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
        "key": "string",
        "value": [
          {}
        ]
      }
    ],
    "type": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RMS SearchResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].id
    string    Specifies the resource ID.
  resources.[N].name
    string    Specifies the resource name.
  resources.[N].provider
    string    Specifies the provider name.
  resources.[N].type
    string    Specifies the resource type.
  resources.[N].region_id
    string    Specifies the region ID.
  resources.[N].project_id
    string    Specifies the project ID in OpenStack.
  resources.[N].project_name
    string    Specifies the project name in OpenStack.
  resources.[N].ep_id
    string    Specifies the enterprise project ID.
  resources.[N].ep_name
    string    Specifies the enterprise project name.
  resources.[N].checksum
    string    Specifies the resource checksum.
  resources.[N].created
    string    Specifies the time when the resource is created.
  resources.[N].updated
    string    Specifies the time when the resource is updated.
  resources.[N].provisioning_state
    string    Specifies the status of the operation that causes the resource change.
  resources.[N].tags.{*}
    string    Specifies the resource tag.
  resources.[N].properties.{*}
    object    Specifies the resource properties.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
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
