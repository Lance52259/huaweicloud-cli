# ListFirewallsByTags

This API is used to query network ACLs using tags.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/firewalls/resource-instances/filter`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Number of records to be queried
    The value can be from 1 to 1000.
    The default value is 1000.
  --offset
    optional    integer    query    The index position. The query starts from the next piece of data indexed by this parameter.
    The value is 0 by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --matches.[N].key
    optional    string    body    Tag key. Currently, the tag key can only be the resource name.
    Maximum length: 128
  --matches.[N].value
    optional    string    body    Tag value. Each value can contain a maximum of 255 Unicode characters.
    Maximum length: 255
  --not_tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --not_tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --not_tags_any.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --not_tags_any.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --sys_tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --sys_tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --tags.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --tags.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --tags_any.[N].key
    optional    string    body    Tag key
    The key cannot be left blank.
    Maximum length: 128
  --tags_any.[N].values.[N]
    optional    array<string>    body    Tag values. If values is left blank, it indicates any_value (querying any value). The values are in the OR relationship.
    Maximum length: 255
  --without_any_tag
    optional    boolean    body    Resources that do not contain any tag listed in without_any_tag will be returned. If this parameter is set to true, all resources without any tag specified in without_any_tag are queried. In this case, tags, tags_any, not_tags, and not_tags_any need to be ignored.
```

## Examples

1. Run `hcloud VPC ListFirewallsByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListFirewallsByTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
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
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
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
    "tags_any": [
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
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud VPC ListFirewallsByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].resource_id
    string    Resource ID
  resources.[N].resource_detail
    string    Resource details that are used for extension. This parameter is left blank by default.
  resources.[N].resource_name
    string    Resource name. This parameter is an empty string by default if there is no resource name.
  resources.[N].tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  resources.[N].tags.[N].value
    string    Tag value
  resources.[N].sys_tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  resources.[N].sys_tags.[N].value
    string    Tag value
  total_count
    integer    Resource quantity
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "2d9cef8c-4e17-40bc-9111-f3fc97b97294",
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "55046c0b-f38e-4bc4-988a-06529b34a7db",
      "resource_name": "network_aclv3_test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ]
    },
    {
      "resource_detail": "",
      "resource_id": "1828c600-793d-4570-987b-ac59f3ef0734",
      "resource_name": "network_aclv3_test",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key5",
          "value": "value5"
        }
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
