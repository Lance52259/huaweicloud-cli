# ListInstanceByTags

This API is used to query the resource instance list.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/{{resource_type}}/resource-instances/filter`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --resource_type
    required    string    path    Resource type.
    **migration**: real-time migration.
    **sync**: real-time synchronization.
    **cloudDataGuard**: real-time disaster recovery.
    **subscription**: data subscription.
    **backupMigration**: backup migration.
    - **replay**: traffic replay.
  --limit
    optional    integer    query    Number of records to be queried, which ranges from 1 to 1000. The default value is 1000.
  --offset
    optional    integer    query    Index position. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The default value is **0**, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --matches.[N].key
    optional    string    body    Key. For example, the key of the key-value pair {"aaa":"bbb"} is "aaa".
  --matches.[N].value
    optional    string    body    Value. For example, the value of the key-value pair {"aaa":"bbb"} is "bbb".
  --tags.[N].key
    optional    string    body    Tag key. For example, the key of the key-value pair {"aaa":"bbb"} is "aaa".
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value. For example, the values of the key-value pair {"aaa":["bbb"]} are ["bbb"].
  --without_any_tag
    optional    boolean    body    Specifies any tag that is not contained in the search criteria. If this parameter is set to **true**, all resources without tags are queried. In this case, the **tags** field is ignored. If this parameter is set to **false** or is not specified, this parameter does not take effect. That is, all resources are queried or resources are filtered by "tags" or "matches".
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ListInstanceByTags/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ListInstanceByTags/v5 --skeleton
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
    "project_id": "value",
    "resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ListInstanceByTags/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  resources.[N].resource_id
    string    Resource ID.
  resources.[N].resource_detail
    string    Resource details. The value is a resource object, used for extension. This parameter is left blank by default.
  resources.[N].resource_name
    string    Resource name.
  resources.[N].tags.[N].key
    string    Tag key. For example, the key of the key-value pair {"aaa":"bbb"} is "aaa".
  resources.[N].tags.[N].value
    string    Tag value. For example, the value of the key-value pair {"aaa":"bbb"} is "bbb".
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "resource_detail": "",
      "resource_id": "2f4af282-d13e-4b10-a1eb-609b47fjb201",
      "resource_name": "DRS-5634",
      "tags": [
        {
          "key": "aaaaa",
          "value": "bbbbb"
        },
        {
          "key": "zzzz",
          "value": ""
        }
      ]
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
