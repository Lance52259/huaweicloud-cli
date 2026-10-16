# ChangeQuotaNew

Modify quota

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/clouddba/change-quota`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --open_num
    optional    integer    body    Modify quota count
```

## Examples

```bash
hcloud DAS ChangeQuotaNew --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].id
    string    Instance ID
  instances.[N].name
    string    Instance name
  instances.[N].status
    string    Instance status
  instances.[N].type
    string    Instance type
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].engine_type
    string    Database engine type
  instances.[N].engine_version
    string    engine version
  instances.[N].port
    string    port
  instances.[N].region
    string    region
  instances.[N].nodes.[N].id
    string    Node ID
  instances.[N].nodes.[N].name
    string    Node name
  instances.[N].nodes.[N].status
    string    Node status
  instances.[N].nodes.[N].role
    string    Node role
  instances.[N].nodes.[N].private_ip
    string    private IP
  instances.[N].nodes.[N].public_ip
    string    public IP
  instances.[N].nodes.[N].group_id
    string    group ID
  instances.[N].nodes.[N].group_name
    string    group name
  instances.[N].network_type
    string    Database source type
  instances.[N].related_instance.[N].id
    string    Instance ID
  instances.[N].related_instance.[N].type
    string    Instance type
  instances.[N].related_instance.[N].name
    string    Instance name
  total_count
    integer    total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
