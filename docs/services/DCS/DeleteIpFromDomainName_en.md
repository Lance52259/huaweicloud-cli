# DeleteIpFromDomainName

This API is used to remove the IP address of a read replica from the domain name. After the removal, the read-only domain name will not be resolved to the IP address.

- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}/groups/{{group_id}}/replications/{{node_id}}/remove-ip`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Shard ID.
  --instance_id
    required    string    path    Instance ID.
  --node_id
    required    string    path    Replica ID.
```

## Examples

```bash
hcloud DCS DeleteIpFromDomainName --cli-profile=profileName --project_id=value --group_id=value --instance_id=value --node_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the IP address removing task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
