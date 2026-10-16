# ListInternet

Queries network access.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/internet`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --eip
    optional    string    query    EIP.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --nat_name
    optional    string    query    NAT gateway name.
```

## Examples

```bash
hcloud Workspace ListInternet --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  internet_infos.[N].vpc_name
    string    VPC name.
  internet_infos.[N].subnet_id
    string    Subnet ID.
  internet_infos.[N].subnet_name
    string    Subnet name.
  internet_infos.[N].nat_id
    string    NAT gateway ID.
  internet_infos.[N].nat_name
    string    NAT gateway name.
  internet_infos.[N].eip
    string    EIP.
  internet_infos.[N].created_at
    string    Creation time.
  internet_infos.[N].status
    string    Status.
  internet_infos.[N].enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "internet_infos": [
    {
      "created_at": "string",
      "eip": "string",
      "enterprise_project_id": "string",
      "nat_id": "string",
      "nat_name": "string",
      "status": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_name": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
