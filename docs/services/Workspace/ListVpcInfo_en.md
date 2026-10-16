# ListVpcInfo

Queries VPCs.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/vpcs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud Workspace ListVpcInfo --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  vpcs.[N].status
    string    VPC status.
  vpcs.[N].id
    string    VPC ID.
  vpcs.[N].name
    string    VPC name.
  vpcs.[N].created_at
    string    Time when the VPC was created.
  vpcs.[N].cidr
    string    Range of available subnets in the VPC.
  vpcs.[N].tenant_id
    string    Tenant ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vpcs": [
    {
      "cidr": "192.168.0.0/16",
      "created_at": "2020-06-15T03:18:19Z",
      "id": "0822226d-cfc3-4794-957d-e22ccf9d83c6",
      "name": "testVpc",
      "status": "OK",
      "tenant_id": "0701429a2500d2972f1ec00c09d96798"
    },
    {
      "cidr": "192.168.0.1/16",
      "created_at": "2020-06-15T03:18:19Z",
      "id": "210a7165-439f-46ea-96a8-3ba3981b6f49",
      "name": "testVpc",
      "status": "OK",
      "tenant_id": "165591746067422e93383dc0c1fe8c66"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
