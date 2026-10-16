# DeleteBaremetalServer

This API is used to delete specified BMS in a batch or one by one.

- Service: BMS (BMS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/baremetalservers/delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --delete_publicip
    required    boolean    body    Specifies whether to delete the EIP bound to the BMS when the BMS is deleted. If you choose not to delete the EIP, the system only unbinds the EIP from the BMS and reserves the EIP.
    The value can be true or false. The default value is false.
    
    true: The EIP bound to the BMS is deleted when the BMS is deleted.
    false: The EIP is unbound from the BMS when the BMS is deleted, but not deleted.
  --servers.[N].id
    required    string    body    Specifies the BMS ID.You can obtain the BMS ID from the BMS console or using the Querying BMSs (Native OpenStack API) API.
  --delete_volume
    optional    boolean    body    Specifies whether to delete a data disk attached to the BMS when the BMS is deleted. If you choose not to delete the data disk, the system only detaches the disk from the BMS and reserves the disk.
    The value can be true or false. The default value is false.
    
    true: The data disk attached to the BMS is deleted when the BMS is deleted.
    false: The data disk is detached from the BMS when the BMS is deleted, but not deleted.
```

## Examples

```bash
hcloud BMS DeleteBaremetalServer --cli-profile=profileName --project_id=value --delete_publicip=true --servers.[N].id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
