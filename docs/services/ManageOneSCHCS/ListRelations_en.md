# ListRelations

Querying the Resource Relationship List

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/access-cfg/v3.1/resource/relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --class_name
    optional    string    query    Resource Model Name
  --limit
    optional    integer    query    Indicates the maximum number of records that can be returned,500 records are returned by default.
  --start
    optional    integer    query    Indicates the start position of a pagination query. The default value is 0.
```

## Examples

```bash
hcloud ManageOneSCHCS ListRelations --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "relations": [
    {
      "cardinality": 4,
      "id": "d3ace8a1-1b0f-4bc1-bef1-20b775920c69",
      "name": "string",
      "source_attr_name": "server_id",
      "source_class_name": "CLOUD_ECS_INSTANCE",
      "source_remark": "string",
      "source_service_id": "ecs",
      "target_attr_name": "id",
      "target_class_name": "CLOUD_EVS_INSTANCE",
      "target_remark": "string",
      "target_service_id": "evs"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
