# ShowDomainOverview

Querying the Tenant Resource Overview

- Service: SWR (SWR)
- API Version: v2
- Request: `GET /v2/manage/overview`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud SWR ShowDomainOverview --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain_id
    string    Tenant ID.
  domain_name
    string    Tenant name.
  namspace_num
    integer    Number of namespaces of the tenant.
  repo_num
    integer    Number of repositories of the tenant.
  image_num
    integer    Number of images of the tenant.
  store_space
    number    Storage size of the tenant.
  downflow_size
    number    Download traffic of the tenant.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "domain_id": "08d353ac5800d23a0f49c019fd113760",
  "domain_name": "",
  "downflow_size": 0,
  "image_num": 36,
  "namspace_num": 36,
  "repo_num": 20,
  "store_space": 99.21
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
