# ShowImportStatus

This API is used to query the ACL import status.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/acl-rule/import-status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --object_id
    required    string    query    **Definition**:
    Protected object ID, which is used to distinguish between Internet border protection and VPC border protection after a CFW is created. You can obtain the ID by calling the [API for querying firewall instances](ListFirewallDetail.xml). Find the value in **data.records.protect_objects.object_id** (The period [.] is used to separate different levels of objects).
    **Constraints**:
    If **type** is set to 0, **object_id** indicates the protected object ID of the Internet border. If **type** is set to **1**, **object_id** indicates the protected object ID of the VPC border. The value of **type** can be obtained from **data.records.protect_objects.type** (The period [.] is used to separate different levels of objects).
    **Range**:
    32-bit UUID
    **Default Value**:
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**:
    Enterprise project ID. If you plan enterprise projects based on your organization's plan, each enterprise project will have such an ID. After this parameter is configured, you can filter assets by enterprise project. You can obtain the enterprise project ID by referring to [Obtaining an Enterprise Project ID](cfw_02_0027.xml).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
```

## Examples

```bash
hcloud CFW ShowImportStatus --cli-profile=profileName --project_id=value --object_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**:
    Protected object ID.
    **Range**:
    N/A
  data.status
    integer    **Definition**
    Rule import status.
    **Constraints**
    N/A
    **Range**
    **0**: no tasks
    **1**: The task is waiting.
    **2**: The task is being executed.
    **3**. The task is successful.
    **4**: The task failed.
    **5**: The task is partially successful.
    **6**: The task failed completely.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "cfb245cf-28b0-4c23-8164-dac013fdfc0c",
    "status": 4
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
