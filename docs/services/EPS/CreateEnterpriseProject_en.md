# CreateEnterpriseProject

This API is used to create an enterprise project.

- Service: EPS (EPS)
- API Version: v1
- Request: `POST /v1.0/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    The value can contain a maximum of 64 characters consisting of letters, digits, underscores (_), and hyphens (-). The name must be unique in the tenant domain and cannot include any form of the word 'default' ('deFaulT', for instance).
  --description
    optional    string    body    The value can contain a maximum of 512 characters.
  --type
    optional    string    body    Enterprise project type.
```

## Examples

```bash
hcloud EPS CreateEnterpriseProject --cli-profile=profileName --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  enterprise_project.id
    string    Enterprise project ID.
  enterprise_project.name
    string    Enterprise project name.
  enterprise_project.description
    string    Enterprise project description.
  enterprise_project.status
    integer    Enterprise project status. 1: The enterprise project is enabled. 2: The enterprise project is disabled.
  enterprise_project.created_at
    string    Time (UTC) when the enterprise project was created. For example, 2018-05-18T06:49:06Z.
  enterprise_project.updated_at
    string    Time (UTC) when the enterprise project was modified. For example, 2018-05-28T02:21:36Z.
  enterprise_project.type
    string    Enterprise project type:
    - prod: indicates a commercial project.
    - poc: indicates a test project.
  enterprise_project.delete_flag
    boolean    Deletion flag. The value false means that the information is not deleted and the value true means that the information is deleted.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "enterprise_project": {
    "created_at": "2016-03-28T00:00:00Z",
    "description": "Description",
    "id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
    "name": "enterprise_project1",
    "status": 1,
    "type": "prod",
    "updated_at": "2016-03-28T00:00:00Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
