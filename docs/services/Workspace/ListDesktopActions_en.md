# ListDesktopActions

Queries desktop power-on/off data.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/desktops/{{desktop_id}}/actions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_id
    required    string    path    Desktop ID.
  --limit
    optional    integer    query    Start position.
  --offset
    optional    integer    query    Maximum number of records on each page.
```

## Examples

```bash
hcloud Workspace ListDesktopActions --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    API response base class, which is used for the response **200** of former APIs and is not included in documents.
  desktop_actions.[N].action
    string    Operation.
  desktop_actions.[N].message
    string    Operation completion status.
  desktop_actions.[N].start_time
    string    Start time.
  desktop_actions.[N].finish_time
    string    End time.
  desktop_actions.[N].result
    string    Result.
  desktop_actions.[N].traceback
    string    Error message.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktop_actions": [
    {
      "action": "stop",
      "finish_time": "2022-05-07T07:20:09.265125",
      "result": "Success",
      "start_time": "2022-05-07T07:20:08.341609"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
