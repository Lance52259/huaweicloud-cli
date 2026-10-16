# ListCentralNetworksByTags

This API is used to query central networks by tag.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/gcn/central-networks/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    List of values with the same key.
```

## Examples

1. Run `hcloud CC ListCentralNetworksByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworksByTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud CC ListCentralNetworksByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_networks": [
    {
      "created_at": "2023-10-09T06:22:40.856Z",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "e096c86f-817c-418c-945c-6b1d8860a15d",
      "name": "name",
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T06:22:40.856Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "0b6ba65808f9d7277f916d44845d271c"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
