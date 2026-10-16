# ListAllProjectsPermissionsForAgency

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query all permissions that have been assigned to an agency.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-INHERIT/domains/{{domain_id}}/agencies/{{agency_id}}/roles/inherited_to_projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agency_id
    required    string    path    Agency ID. For details about how to obtain an agency ID, see [Obtaining an Agency Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM ListAllProjectsPermissionsForAgency/v3 --cli-profile=profileName --agency_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  roles.[N].id
    string    Permission ID.
  roles.[N].links.self
    string    Resource link.
  roles.[N].name
    string    Permission name.
  links.self
    string    Resource link.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": {
    "self": "https://internal.iam.ctcclouddev.com/v3.0/OS-INHERIT/domains/05b09b4723001dc90f27c0008f8b15a0/agencies/08c6652e86801d234f01c00078308dd7/roles/inherited_to_projects"
  },
  "roles": [
    {
      "id": "04570dfe267c45a3940e1ae9de868282",
      "links": {
        "self": "https://internal.iam.ctcclouddev.com/v3/roles/04570dfe267c45a3940e1ae9de868282"
      },
      "name": "system_all_154"
    },
    {
      "id": "1bf20f1adba94747a6e02e1be3810067",
      "links": {
        "self": "https://internal.iam.ctcclouddev.com/v3/roles/1bf20f1adba94747a6e02e1be3810067"
      },
      "name": "test1_admin"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
