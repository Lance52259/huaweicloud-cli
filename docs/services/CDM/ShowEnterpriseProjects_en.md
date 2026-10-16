# ShowEnterpriseProjects

This API is used to query all enterprise projects.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/enterprise-projects`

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
hcloud CDM ShowEnterpriseProjects --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N].cluster_id
    string    Cluster ID
  resources.[N].sys_tags.[N].value
    string    Enterprise project ID
  resources.[N].sys_tags.[N].key
    string    The value is fixed at **_sys_enterprise_project_id**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "cluster_id": "2b2a676f-0b91-4ad5-8c24-ec61be586fd1",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "1ce45885-4033-40d2-bdde-d4dbaceb387d"
        }
      ]
    },
    {
      "cluster_id": "387f8b24-c4b0-4211-97fe-745d0e88dc88",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": 0
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
