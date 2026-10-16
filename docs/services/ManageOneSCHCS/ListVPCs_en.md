# ListVPCs

Query the list of VPCs in a specified project at the tenant side.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/vpcs`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --id
    optional    string    query    Indicates a VPC ID used for an exact query.
  --limit
    optional    string    query    Indicates the number of items displayed on each page. The value must be a non-negative integer.
  --name
    optional    string    query    Indicates a VPC name used for an exact query.
  --start
    optional    string    query    Indicates the start item for the pagination query. The value must be a non-negative integer.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListVPCs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVPCs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListVPCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "vpcs": [
    {
      "create_time": "2019-01-31 09:44:58",
      "description": null,
      "name": "vpc_f128",
      "project_id": "64b1a319210c4b2f9cd3295e8ae9fe3a",
      "region_id": "cn-global-2",
      "tenancy": "2019-03-02 15:59:59",
      "user_id": "666ce2538cd942ce9dfed80d5885f0ae",
      "vpc_id": "dec986af-e87b-4d86-9d79-7e1ff0d8400f"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
