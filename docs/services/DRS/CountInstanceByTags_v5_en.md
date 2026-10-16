# CountInstanceByTags

This API is used to query the number of resource instances.

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/{{resource_type}}/resource-instances/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DRS CountInstanceByTags/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CountInstanceByTags/v5 --skeleton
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
  }
}
```

```bash
hcloud DRS CountInstanceByTags/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
