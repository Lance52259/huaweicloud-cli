# ListSecurityGroups

Querying the Security Group List.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/security-groups`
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
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The value must be an integer ranging from 1 to 100.
  --name
    optional    string    query    Indicates the security group name. Security groups will be filtered by the name.
  --start
    optional    string    query    Indicates the start position of the query. The value must be a non-negative integer.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListSecurityGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListSecurityGroups --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListSecurityGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "securityGroups": [
    {
      "id": "123",
      "rules": "2",
      "sgDesc": "123",
      "sgId": "321",
      "sgName": "321",
      "vmList": [
        {
          "vmId": "123",
          "vmName": "123",
          "vmUri": "",
          "vmUrn": ""
        }
      ],
      "vmNum": "1"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
