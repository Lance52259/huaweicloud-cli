# GetVPC

Query the details of the VPC with a specified ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/vpcs/{{vpc_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --vpc_id
    required    string    path    Indicates a VPC ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
```

## Examples

```bash
hcloud ManageOneSCHCS GetVPC --cli-profile=profileName --vpc_id=value --cloud_infra_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2019-01-31 10:58:40",
  "description": null,
  "name": "vpc_9a59",
  "project_id": "64b1a319210c4b2f9cd3295e8ae9fe3a",
  "region_id": "cn-global-2",
  "tenancy": "2019-03-02 15:59:59",
  "user_id": "b15d490e45ce4c7aaf2fae3221552bea",
  "vpc_id": "92ca265f-b5ae-42b9-a98a-831982ac8a6a"
}
```

## Common Error Codes

No built-in error code data for this service.
