# ListApplicationView

Query application, component, and group name list.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/application-view/search`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    required    integer    query    number of entries displayed per page in pagination query.
  --code_list
    optional    array<string>    query    Application, component, group code list.
  --is_collection
    optional    boolean    query    is collection.
  --marker
    optional    string    query    Pagination parameters, last ID of the previous page request.
  --name_like
    optional    string    query    Fuzzy name matching, supporting fuzzy queries.
  --page_no
    optional    integer    query    Pagination and Page Numbers.
```

## Examples

1. Run `hcloud COC ListApplicationView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListApplicationView --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "code_list": [
      "value1"
    ],
    "is_collection": true,
    "limit": 1,
    "marker": "value",
    "name_like": "value",
    "page_no": 1
  }
}
```

```bash
hcloud COC ListApplicationView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    cloudcmdb uuid
  data.[N].name
    string    name of the application, group, or component
  data.[N].code
    string    application or group or component code
  data.[N].type
    string    application or group or component
  data.[N].parent_id
    string    parent node ID, which is the ID of the parent node of the path where the query result is located
  data.[N].component_id
    string    component id
  data.[N].application_id
    string    application id
  data.[N].path
    string    path of the node is composed of IDs such as application, component, and group.
  data.[N].vendor
    string    Cloud Service Provider Information
  data.[N].related_domain_id
    string    ID of the domain to which the cross-account resource belongs
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "application_id": "686386a9521f2d5e06e41de8",
      "code": "6863870e521f2d5e06e41deb",
      "component_id": null,
      "id": "6863870e521f2d5e06e41deb",
      "name": "testcomponents_test55",
      "parent_id": "686386a9521f2d5e06e41de8",
      "path": "686386a9521f2d5e06e41de8.6863870e521f2d5e06e41deb",
      "related_domain_id": null,
      "type": "component",
      "vendor": null
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
