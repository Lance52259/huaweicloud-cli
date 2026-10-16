# ListNatGatewayByTag

- This API is used to query public NAT gateways by tag.
- Tag Management Service (TMS) uses this API to filter and list public NAT gateways.
- By default, public NAT gateways and their tags are sorted by creation time in descending order.

- Service: NAT (NAT)
- API Version: v2
- Request: `POST /v3/{{project_id}}/nat_gateways/resource_instances/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    required    string    body    - Specifies the operation to be performed. The value can only be **filter** or **count**.
    - **filter** indicates pagination query. **count** indicates that the total number of query results meeting the search criteria will be returned.
  --limit
    optional    string    body    Specifies the number of records to be queried. This parameter is not available when **action** is set to **count**. When **action** is set to **filter**, the default value is **1000**, which is also the maximum value. The minimum value is **1**. The value cannot be a negative number.
  --matches.[N].key
    optional    string    body    Specifies the tag key. The value can only be **resource_name**.
  --matches.[N].value
    optional    string    body    Specifies the tag value. It can contain a maximum of 255 Unicode characters.
  --not_tags.[N].key
    optional    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. (The system does not verify **key** when searching for resources.) **key** cannot be left blank, be an empty string, or be only spaces. Before using **key**, delete spaces before and after the value.
  --not_tags.[N].values.[N]
    optional    array<string>    body    - Specifies the tag value list. Each value can contain a maximum of 255 Unicode characters and cannot contain spaces. Before verification, delete spaces before and after the value. Note the following when adding a tag:
    - The asterisk (*) is a reserved character. The value can be empty but cannot be left blank.
    - If a tag value starts with \*, the string following \* is fuzzily matched.
    - If **values** is left blank, it indicates **any_value** (querying any value). The resources containing one or more values listed in **values** will be found and displayed.
  --not_tags_any.[N].key
    optional    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. (The system does not verify **key** when searching for resources.) **key** cannot be left blank, be an empty string, or be only spaces. Before using **key**, delete spaces before and after the value.
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    - Specifies the tag value list. Each value can contain a maximum of 255 Unicode characters and cannot contain spaces. Before verification, delete spaces before and after the value. Note the following when adding a tag:
    - The asterisk (*) is a reserved character. The value can be empty but cannot be left blank.
    - If a tag value starts with \*, the string following \* is fuzzily matched.
    - If **values** is left blank, it indicates **any_value** (querying any value). The resources containing one or more values listed in **values** will be found and displayed.
  --offset
    optional    string    body    Specifies the index position.
    The query starts from the next piece of data indexed by this parameter. This parameter is not required when you query data on the first page. The value in the response returned for querying data on the previous page will be included in this parameter for querying data on subsequent pages. This parameter is not available when **action** is set to **count**. When **action** is set to **filter**, the value must be a positive number, and the default value is **0**.
  --tags.[N].key
    optional    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. (The system does not verify **key** when searching for resources.) **key** cannot be left blank, be an empty string, or be only spaces. Before using **key**, delete spaces before and after the value.
  --tags.[N].values.[N]
    optional    array<string>    body    - Specifies the tag value list. Each value can contain a maximum of 255 Unicode characters and cannot contain spaces. Before verification, delete spaces before and after the value. Note the following when adding a tag:
    - The asterisk (*) is a reserved character. The value can be empty but cannot be left blank.
    - If a tag value starts with \*, the string following \* is fuzzily matched.
    - If **values** is left blank, it indicates **any_value** (querying any value). The resources containing one or more values listed in **values** will be found and displayed.
  --tags_any.[N].key
    optional    string    body    Specifies the tag key. A key can contain up to 128 Unicode characters. (The system does not verify **key** when searching for resources.) **key** cannot be left blank, be an empty string, or be only spaces. Before using **key**, delete spaces before and after the value.
  --tags_any.[N].values.[N]
    optional    array<string>    body    - Specifies the tag value list. Each value can contain a maximum of 255 Unicode characters and cannot contain spaces. Before verification, delete spaces before and after the value. Note the following when adding a tag:
    - The asterisk (*) is a reserved character. The value can be empty but cannot be left blank.
    - If a tag value starts with \*, the string following \* is fuzzily matched.
    - If **values** is left blank, it indicates **any_value** (querying any value). The resources containing one or more values listed in **values** will be found and displayed.
```

## Examples

1. Run `hcloud NAT ListNatGatewayByTag --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud NAT ListNatGatewayByTag --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "limit": "value",
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "not_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "not_tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "offset": "value",
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags_any": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud NAT ListNatGatewayByTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Specifies the resource ID.
  resources.[N].resource_detail
    object    Specifies resource details. The value is a resource object used for extension. This parameter is left blank by default.
  resources.[N].tags.[N].key
    string    Specifies the tag key. A key can contain up to 128 Unicode characters. **key** cannot be left blank. A key cannot contain ASCII characters (0–31 decimal) nor the following characters:
    *<>\=
  resources.[N].tags.[N].value
    string    Specifies the tag value. Each value can contain up to 255 Unicode characters and can be an empty string. A value cannot contain ASCII characters (0–31 decimal) nor the following characters:
    *<>\=
  resources.[N].resource_name
    string    Specifies the resource name. This parameter is an empty string by default if there is no resource name.
  total_count
    integer    Specifies the total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "e5ad289f-9c56-4daf-b08b-2e53a983473a",
      "resource_name": "nat_gateways",
      "tags": [
        {
          "key": "key2",
          "value": "value4"
        },
        {
          "key": "key2",
          "value": "value3"
        }
      ]
    }
  ],
  "total_count": 1000
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
