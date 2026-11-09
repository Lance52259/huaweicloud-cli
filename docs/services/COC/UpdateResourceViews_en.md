# UpdateResourceViews

Update CMDB Cross-Account Resource View.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/resource/views/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    view id.
  --name
    required    string    body    view name.
  --organization_unit_ids.[N]
    required    array<string>    body    organizational unit id.
  --resource_types.[N]
    required    array<string>    body    resource type list.
  --view_type
    required    string    body    view type.
  --domain_ids.[N]
    optional    array<string>    body    The list consists of tenant account IDs included in the view.
  --organization_id
    optional    string    body    organization id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateResourceViews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateResourceViews --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domain_ids": [
      {}
    ],
    "name": "name-test",
    "organization_id": "organizationalId",
    "organization_unit_ids": [
      {}
    ],
    "resource_types": [
      {}
    ],
    "view_type": "organizational"
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateResourceViews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    view id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "686b63cb101fbf1cdab37803"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
