# ShowHotkeyTaskDetails

This API is used to query the hot key analysis details.

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/hotkey-task/{{hotkey_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hotkey_id
    required    string    path    ID of a hot key analysis task.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS ShowHotkeyTaskDetails --cli-profile=profileName --project_id=value --hotkey_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Hot key analysis record ID.
  instance_id
    string    Instance ID.
  status
    string    Analysis task status.
  scan_type
    string    Analysis mode.
  created_at
    string    Time when an analysis task is created. The format is "2020-06-15T02:21:18.669Z".
  started_at
    string    Time when an analysis task started. The format is "2020-06-15T02:21:18.669Z". (The value is null and is not returned when the analysis task is being created.)
  finished_at
    string    Time when an analysis task ended. The format is "2020-06-15T02:21:18.669Z". (The value is null and is not returned when the analysis task is being created.)
  num
    integer    Number of hot keys.
  keys.[N].name
    string    Key name.
  keys.[N].type
    string    Key type.
  keys.[N].shard
    string    Shard where the hot key is located. This parameter is supported only when the instance type is cluster. The format is **ip:port**.
  keys.[N].db
    integer    Database where the hot key is located.
  keys.[N].size
    integer    Size of the key value.
  keys.[N].unit
    string    Unit of the key size. When the key type is string, the unit is byte. When the key type is list, set, zset, or hash, the unit is count.
  keys.[N].freq
    integer    Access frequency of a key within a specific period of time.
    
     The value is the logarithmic access frequency counter. The maximum value is 255, which indicates 1 million access requests. After the frequency reaches 255, the value will no longer increase even if access requests continue to increase. The value will decrease by 1 for every minute during which the key is not accessed.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2020-06-15T02:21:18.669Z",
  "finished_at": "2020-06-15T02:21:25.588Z",
  "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "keys": [
    {
      "db": 0,
      "freq": 4,
      "name": "dcs-hotkey-test",
      "shard": "192.168.1.134:6379",
      "size": 3000,
      "type": "string",
      "unit": "byte"
    }
  ],
  "scan_type": "manual",
  "started_at": "2020-06-15T02:21:23.534Z",
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DCS.4922",
  "error_msg": "Does not support hotkey analyze."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
