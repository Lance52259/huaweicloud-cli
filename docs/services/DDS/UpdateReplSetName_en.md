# UpdateReplSetName

Update ReplSetName

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/replica-set/name`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --name
    required    string    body    Connection Address Replication Set Name:All hosts in a replica set must have the same set name. Character limit: a string of 3 to 128 characters, consisting of uppercase letters, lowercase letters, digits, and underscores (_), starting with a letter
```

## Examples

```bash
hcloud DDS UpdateReplSetName --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Indicates the job ID.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": " 6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```
### Error response example (HTTP 406)

```json
{
  "error_code": "DBS.280328",
  "error_msg": "current instance is not allowed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
